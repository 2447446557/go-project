package server

import (
	"context"
	"fmt"
	"os"
	"time"

	"ant/comqtt/v2_5_0/cluster/log"

	"ant/comqtt/v2_5_0/config"
	"ant/comqtt/v2_5_0/mqtt"
	"ant/comqtt/v2_5_0/mqtt/hooks/auth"
	"ant/comqtt/v2_5_0/mqtt/hooks/storage/badger"
	"ant/comqtt/v2_5_0/mqtt/hooks/storage/bolt"
	"ant/comqtt/v2_5_0/mqtt/hooks/storage/redis"
	"ant/comqtt/v2_5_0/mqtt/listeners"
	"ant/comqtt/v2_5_0/plugin"
	hauth "ant/comqtt/v2_5_0/plugin/auth/http"
	mauth "ant/comqtt/v2_5_0/plugin/auth/mysql"
	pauth "ant/comqtt/v2_5_0/plugin/auth/postgresql"
	rauth "ant/comqtt/v2_5_0/plugin/auth/redis"
	cokafka "ant/comqtt/v2_5_0/plugin/bridge/kafka"

	rv8 "github.com/go-redis/redis/v8"
	"go.etcd.io/bbolt"
)

// func mqttBroker(ctx context.Context, confFile string) {

// 	onError(err, "")
// }

func mqttBroker(ctx context.Context, cfg *config.Config) *mqtt.Server {
	var err error
	//init log
	log.Init(&cfg.Log)
	if cfg.Log.Enable && cfg.Log.Output == log.OutputFile {
		fmt.Println("log output to the files, please check")
	}

	// create server instance and init hooks
	cfg.Mqtt.Options.Logger = log.Default()
	cfg.Mqtt.Options.InlineClient = true
	server := mqtt.New(&cfg.Mqtt.Options)
	log.Info("ant broker server initializing...")
	initStorage(server, cfg)
	initAuth(server, cfg)
	initBridge(server, cfg)

	// gen tls config
	var listenerConfig *listeners.Config
	if tlsConfig, err := config.GenTlsConfig(cfg); err != nil {
		onError(err, "")
	} else {
		if tlsConfig != nil {
			listenerConfig = &listeners.Config{TLSConfig: tlsConfig}
		}
	}
	log.Warn("err.Error()")
	// add tcp listener
	tcp := listeners.NewTCP("tcp", cfg.Mqtt.TCP, listenerConfig)
	onError(server.AddListener(tcp), "add tcp listener")

	// add websocket listener
	ws := listeners.NewWebsocket("ws", cfg.Mqtt.WS, listenerConfig)
	onError(server.AddListener(ws), "add websocket listener")

	// add http listener
	http := listeners.NewHTTPStats("stats", cfg.Mqtt.HTTP, nil, server.Info)
	onError(server.AddListener(http), "add http listener")

	// add event hook
	err = server.AddHook(new(AntHook), map[string]any{})
	if err != nil {
		log.Fatal(err.Error())
	}

	//log.Info("ant broker server started")

	return server
}

func initAuth(server *mqtt.Server, conf *config.Config) {
	logMsg := "init auth"
	if conf.Auth.Way == config.AuthModeAnonymous {
		server.AddHook(new(auth.AllowHook), nil)
	} else if conf.Auth.Way == config.AuthModeUsername || conf.Auth.Way == config.AuthModeClientid || conf.Auth.Way == config.AuthModeUsernameOrClientid {
		switch conf.Auth.Datasource {
		case config.AuthDSRedis:
			opts := rauth.Options{}
			onError(plugin.LoadYaml(conf.Auth.ConfPath, &opts), logMsg)
			onError(server.AddHook(new(rauth.Auth), &opts), logMsg)
		case config.AuthDSMysql:
			opts := mauth.Options{}
			onError(plugin.LoadYaml(conf.Auth.ConfPath, &opts), logMsg)
			onError(server.AddHook(new(mauth.Auth), &opts), logMsg)
		case config.AuthDSPostgresql:
			opts := pauth.Options{}
			onError(plugin.LoadYaml(conf.Auth.ConfPath, &opts), logMsg)
			onError(server.AddHook(new(pauth.Auth), &opts), logMsg)
		case config.AuthDSHttp:
			opts := hauth.Options{}
			onError(plugin.LoadYaml(conf.Auth.ConfPath, &opts), logMsg)
			onError(server.AddHook(new(hauth.Auth), &opts), logMsg)
		}
	} else {
		onError(config.ErrAuthWay, logMsg)
	}
}

func initStorage(server *mqtt.Server, conf *config.Config) {
	logMsg := "init storage"
	switch conf.StorageWay {
	case config.StorageWayBolt:
		onError(server.AddHook(new(bolt.Hook), &bolt.Options{
			Path: conf.StoragePath,
			Options: &bbolt.Options{
				Timeout: 500 * time.Millisecond,
			},
		}), logMsg)
	case config.StorageWayBadger:
		onError(server.AddHook(new(badger.Hook), &badger.Options{
			Path: conf.StoragePath,
		}), logMsg)
	case config.StorageWayRedis:
		onError(server.AddHook(new(redis.Hook), &redis.Options{
			HPrefix: conf.Redis.HPrefix,
			Options: &rv8.Options{
				Addr:     conf.Redis.Options.Addr,
				DB:       conf.Redis.Options.DB,
				Password: conf.Redis.Options.Password,
			},
		}), logMsg)
	}
}

func initBridge(server *mqtt.Server, conf *config.Config) {
	logMsg := "init bridge"
	if conf.BridgeWay == config.BridgeWayNone {
		return
	} else if conf.BridgeWay == config.BridgeWayKafka {
		opts := cokafka.Options{}
		onError(plugin.LoadYaml(conf.BridgePath, &opts), logMsg)
		onError(server.AddHook(new(cokafka.Bridge), &opts), logMsg)
	}
}

// onError handle errors and simplify code
func onError(err error, msg string) {
	if err != nil {
		log.Error(msg, "error", err)
		os.Exit(1)
	}
}
