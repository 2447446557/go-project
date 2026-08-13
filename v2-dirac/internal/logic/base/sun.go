package base

import (
	"context"
	v1 "dirac/api/v1/base/v1"
	"dirac/utility/sunraise"
	"github.com/gogf/gf/v2/os/gtime"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
)

func init() {
	v1.RegisterISunAPI(Sun())
}

type sSun struct{}

func Sun() *sSun {
	return &sSun{}
}

func (s sSun) GetSun(ctx context.Context, req *v1.GetSunReq) (res *v1.GetSunRes, err error) {
	if req.Date == nil || req.Date.IsZero() {
		req.Date = gtime.Now()
	}

	r, err := sunraise.GetSunRiseAndSunset(ctx, req.Date)

	if err != nil {
		return nil, err
	}
	return &v1.GetSunRes{
		SunRaise: r.Rise,
		SunDown:  r.Down,
	}, nil
}
