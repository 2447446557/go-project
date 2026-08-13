package sunraise

import (
	"context"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/starainrt/astro/sun"
)

type Sun struct {
	Rise string
	Down string
}

func GetSunRiseAndSunset(ctx context.Context, time *gtime.Time) (*Sun, error) {
	longitude, err := g.Cfg().Get(ctx, "region.longitude")
	if err != nil {
		glog.Errorf(ctx, "region longitude:%v", err)
		return nil, err
	}
	if longitude == nil {
		glog.Error(ctx, "region longitude not config")
		return nil, gerror.New("region longitude not config")
	}

	latitude, err := g.Cfg().Get(ctx, "region.latitude")
	if err != nil {
		glog.Errorf(ctx, "region latitude:%v", err)
		return nil, err
	}
	if latitude == nil {
		glog.Error(ctx, "region latitude not config")
		return nil, gerror.New("region latitude not config")
	}

	raise, err := sun.RiseTime(time.Time, longitude.Float64(), latitude.Float64(), 0, true)
	if err != nil {
		glog.Errorf(ctx, "astro get sun rise:%v", err)
		return nil, err
	}
	down, err := sun.DownTime(time.Time, longitude.Float64(), latitude.Float64(), 0, true)
	if err != nil {
		glog.Errorf(ctx, "astro get sun rise:%v", err)
		return nil, err
	}
	return &Sun{
		Rise: gtime.NewFromTime(raise).Format("H:i:s"),
		Down: gtime.NewFromTime(down).Format("H:i:s"),
	}, nil
}
