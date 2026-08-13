package mqttV5

import (
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"net/url"
	"time"

	"github.com/gogf/gf/frame/g"
	"github.com/gogf/gf/os/glog"
	"github.com/gogf/gf/util/gconv"
	"github.com/robfig/cron"

	"messier/app/iot/guard/device"
	"messier/app/util/tools"
)

type metricKV struct {
	Metric string  `json:"metric"`
	Type   string  `json:"type"`
	Value  float64 `json:"value"`
}

type deviceMetricsPayload struct {
	Device  string     `json:"device"`
	Metrics []metricKV `json:"metrics"`
	Ts      int64      `json:"ts"`
}

type metricsPayload struct {
	GatewayID string                 `json:"gateway_id"`
	Iface     string                 `json:"iface"`
	Device    string                 `json:"device,omitempty"`
	Metrics   []metricKV             `json:"metrics"`
	Devices   []deviceMetricsPayload `json:"devices,omitempty"`
	Ip        string                 `json:"ip,omitempty"`
	Ts        int64                  `json:"ts"`
}

// config models

type metersInterfaceCfg struct {
	Enable bool   `json:"enable"`
	Cron   string `json:"cron"`
}

type metersExportCfg struct {
	Enable bool   `json:"enable"`
	Cron   string `json:"cron"`
	URI    string `json:"uri"`
	Topic  string `json:"topic"`
}

type metersCfg struct {
	Interface metersInterfaceCfg `json:"interface"`
	Export    metersExportCfg    `json:"export"`
}

// StartMetrics starts cron jobs based on config.meters
func StartMetrics() {
	cfg := loadMetersCfg()
	if cfg.Interface.Enable {
		startInterfaceCron(cfg.Interface.Cron)
	}
	if cfg.Export.Enable {
		startExportCron(cfg.Export.Cron, cfg.Export.URI, cfg.Export.Topic)
	}
}

// StopMetrics stops all metrics-related cron jobs
func StopMetrics() {
	stopInterfaceCron()
	stopExportCron()
}

// internal: config load
func loadMetersCfg() metersCfg {
	var mc metersCfg
	// defaults
	mc.Interface.Enable = false
	mc.Interface.Cron = "@every 5m"
	mc.Export.Enable = false
	mc.Export.Cron = "@every 5m"
	mc.Export.URI = "http://127.0.0.1:9182/metrics"
	mc.Export.Topic = "gw/%v/metrics/node"

	// read from g.Cfg()
	if m := g.Cfg().GetMap("meters.interface"); m != nil {
		_ = gconv.Struct(m, &mc.Interface)
	}
	if m := g.Cfg().GetMap("meters.export"); m != nil {
		_ = gconv.Struct(m, &mc.Export)
	}
	return mc
}

// interface metrics cron (one shared cron)
var (
	interfaceCron *cron.Cron
	exportCron    *cron.Cron
)

func startInterfaceCron(spec string) {
	stopInterfaceCron()
	if spec == "" {
		spec = "@every 5m"
	}
	interfaceCron = cron.New()
	_ = interfaceCron.AddFunc(spec, func() {
		publishAllGatewaysInterfaceMetrics()
	})
	interfaceCron.Start()
}

func stopInterfaceCron() {
	if interfaceCron != nil {
		interfaceCron.Stop()
		interfaceCron = nil
	}
}

func startExportCron(spec, uri, topicTpl string) {
	stopExportCron()
	if spec == "" {
		spec = "@every 5m"
	}
	if uri == "" || topicTpl == "" {
		return
	}
	exportCron = cron.New()
	_ = exportCron.AddFunc(spec, func() {
		forwardExporter(uri, topicTpl)
	})
	exportCron.Start()
}

func stopExportCron() {
	if exportCron != nil {
		exportCron.Stop()
		exportCron = nil
	}
}

// publish for all enabled gateways
func publishAllGatewaysInterfaceMetrics() {
	for _, gw := range ReportServiceGWList {
		if gw == nil || gw.Client == nil || gw.Status != 1 || !gw.Enable {
			continue
		}
		gw.publishMetrics()
	}
}

// startMetricsCron (legacy per-gateway) is no longer used; use config-driven cron above

func (c *ReportServiceGW) publishMetrics() {
	if c == nil || c.Client == nil || c.Status != 1 || !c.Enable {
		return
	}

	device.CollectInterfaceMap.Lock.RLock()
	defer device.CollectInterfaceMap.Lock.RUnlock()

	topic := fmt.Sprintf("gw/%s/metrics", c.Param.ClientID)
	ip, err := tools.GetIPAddress()
	if err != nil {
		glog.Error(err)
		return
	}

	for _, coll := range device.CollectInterfaceMap.Coll {
		if coll == nil {
			continue
		}
		// interface-level totals
		total := len(coll.DeviceNodeMap)
		online := 0
		batchMilli := 0.0
		dPayloads := make([]deviceMetricsPayload, 0, len(coll.DeviceNodeMap))
		for _, n := range coll.DeviceNodeMap {
			// duration in ms string (e.g. "123ms") -> float ms
			var durMs float64
			if len(n.Duration) > 2 {
				durMs = gconv.Float64(n.Duration[:len(n.Duration)-2])
			}
			dPayload := deviceMetricsPayload{
				Device: n.Name,
				Metrics: []metricKV{
					{Metric: "gw_device_collect_total_current", Type: "gauge", Value: gconv.Float64(n.CommTotalCnt)},
					{Metric: "gw_device_collect_success_current", Type: "gauge", Value: gconv.Float64(n.CommSuccessCnt)},
					{Metric: "gw_device_collect_duration_current", Type: "gauge", Value: tools.SaveTwoDecimal(2, durMs/1000)},
				},
				Ts: time.Now().UnixMicro(),
			}
			dPayloads = append(dPayloads, dPayload)
			if n.CommStatus == "onLine" {
				online++
			}
			batchMilli += durMs
		}
		gatewayName := g.Cfg().GetString("gw.name")
		if gatewayName == "" {
			gatewayName = "unknown"
		}
		payload := metricsPayload{
			GatewayID: gatewayName,
			Iface:     coll.CollInterfaceName,
			Metrics: []metricKV{
				{Metric: "gw_interface_devices_total", Type: "gauge", Value: gconv.Float64(total)},
				{Metric: "gw_interface_devices_online", Type: "gauge", Value: gconv.Float64(online)},
				{Metric: "gw_interface_duration_current", Type: "gauge", Value: tools.SaveTwoDecimal(2, batchMilli/1000)},
			},
			Devices: dPayloads,
			Ip:      ip,
			Ts:      time.Now().UnixMicro(),
		}

		buf, err := json.Marshal(payload)
		if err != nil {
			glog.Error(err)
			continue
		}
		_ = c.Publish(topic, buf)
	}
}

// export: scrape HTTP metrics and forward via MQTT
func forwardExporter(uri string, topicTpl string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, uri, nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		glog.Warningf("export scrape failed: %v", err)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		glog.Warningf("export scrape non-2xx: %v", resp.Status)
		return
	}
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		glog.Warningf("export read failed: %v", err)
		return
	}

	u, _ := url.Parse(uri)
	instance := ""
	if u != nil {
		instance = u.Host
	}
	ts := time.Now().Unix()

	type exportPayload struct {
		GatewayID       string `json:"gateway_id"`
		NodeSrcInstance string `json:"node_src_instance"`
		Content         string `json:"content"`
		Ts              int64  `json:"ts"`
	}
	gatewayName := g.Cfg().GetString("gw.name")
	if gatewayName == "" {
		gatewayName = "unknown"
	}
	for _, gw := range ReportServiceGWList {
		if gw == nil || gw.Client == nil || gw.Status != 1 || !gw.Enable {
			continue
		}
		topic := fmt.Sprintf(topicTpl, gw.Param.ClientID)
		payload := exportPayload{
			GatewayID:       gatewayName,
			NodeSrcInstance: instance,
			Content:         string(body),
			Ts:              ts,
		}
		buf, err := json.Marshal(payload)
		if err != nil {
			glog.Warningf("export marshal failed: %v", err)
			continue
		}
		_ = gw.Publish(topic, buf)
	}
}
