package equipment

import (
	"context"
	"dataFaker/equipment/define"
	"fmt"
	"github.com/gogf/gf/os/glog"
	"github.com/gogf/gf/util/gconv"
	"github.com/gogf/gf/v2/frame/g"
	"sort"
	"testing"
)

func TestGetLabel(t *testing.T) {
	tests := []struct {
		name    string
		want    []define.Label
		wantErr bool
	}{
		// TODO: Add test cases.
		{},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := GetLabel()
			if (err != nil) != tt.wantErr {
				t.Errorf("GetLabel() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			g.Dump(got)
		})
	}
}

func TestGetDeviceProperties(t *testing.T) {
	type v struct {
		Label string  `json:"label"`
		Name  string  `json:"name"`
		Value float64 `json:"value"`
	}
	type S struct {
		ID    string `json:"ID"`
		Name  string `json:"name"`
		Value []v    `json:"value"`
	}
	label, _ := GetLabel()
	res := make([]S, 0, len(label))
	for _, d := range label {
		va := make([]v, 0, len(d.Detail))
		for k2, v2 := range d.Detail {
			va = append(va, v{
				Label: gconv.String(v2),
				Name:  k2,
				Value: 0,
			})
		}
		res = append(res, S{
			ID:    fmt.Sprintf("%03d", d.ID),
			Name:  d.Name,
			Value: va,
		})
	}
	sort.Slice(res, func(i, j int) bool {
		return res[i].ID < res[j].ID
	})
	for _, re := range res {
		id, err := g.DB().InsertAndGetId(context.TODO(), `dict_data`, g.Map{
			"dict_label": re.Name,
			"dict_value": re.ID,
			"dict_type":  "equipment_update",
			"parent_id":  0,
		})
		if err != nil {
			return
		}
		for _, v2 := range re.Value {
			g.DB().InsertAndGetId(context.TODO(), `dict_data`, g.Map{
				"dict_label": v2.Label,
				"dict_value": v2.Name,
				"dict_type":  "equipment_update",
				"parent_id":  id,
			})
		}
		glog.Debug(re.ID, re.Name, re.Value)
	}

}
