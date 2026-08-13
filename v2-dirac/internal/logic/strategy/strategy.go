package strategy

import (
	"context"
	v1 "dirac/api/v1/strategy"
	"dirac/internal/dao"
	"dirac/internal/model/entity"
	"dirac/utility/message"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/google/uuid"
	"golang.org/x/exp/rand"
)

func init() {
	v1.RegisterIStrategyAPI(Strategy())
}

type sStrategy struct{}

func (s *sStrategy) StrategySetNew(ctx context.Context, req *v1.StrategySetNewReq) (res *v1.StrategySetRes, err error) {
	res = &v1.StrategySetRes{}
	strategy := &entity.ControlStrategy{
		StrategyId:    req.StrategyId,
		Name:          req.Name,
		ExecutionTime: gtime.New(req.ExecutionTime),
		PlanStart:     req.PlanStart,
		PlanEnd:       req.PlanEnd,
		RepeatMode:    req.RepeatMode,
		PlanFrequency: req.PlanFrequency,
		CreatedAt:     gtime.Now(),
	}
	strategyUpdate := g.Map{
		dao.ControlStrategy.Columns().Name:          req.Name,
		dao.ControlStrategy.Columns().ExecutionTime: gtime.New(req.ExecutionTime),
		dao.ControlStrategy.Columns().PlanStart:     req.PlanStart,
		dao.ControlStrategy.Columns().PlanEnd:       req.PlanEnd,
		dao.ControlStrategy.Columns().RepeatMode:    req.RepeatMode,
		dao.ControlStrategy.Columns().PlanFrequency: req.PlanFrequency,
	}

	strategyTimeList := make([]*entity.ControlStrategyTime, 0)
	for _, list := range req.DayTimeList {
		strategyTimeList = append(strategyTimeList, &entity.ControlStrategyTime{
			StrategyId:   req.StrategyId,
			DayStartTime: list.DayStartTime,
			StartType:    list.StartType,
			Param:        list.Param,
			CreatedAt:    gtime.Now(),
		})
	}
	isExit := false
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		exit, innerErr := dao.ControlStrategy.Ctx(ctx).Where(dao.ControlStrategy.Columns().StrategyId, req.StrategyId).Value(dao.ControlStrategy.Columns().CreatedAt)
		if innerErr != nil {
			return err
		}
		if exit.IsNil() {
			_, err = dao.ControlStrategy.Ctx(ctx).Data(strategy).Insert()
			if err != nil {
				glog.Error(ctx, "insert strategy table err: ", err)
				return err
			}
		} else {
			isExit = true
			_, err = dao.ControlStrategy.Ctx(ctx).Where(dao.ControlStrategy.Columns().StrategyId, req.StrategyId).Data(strategyUpdate).Update()
			if err != nil {
				glog.Error(ctx, "update strategy table err: ", err)
				return err
			}

			_, err = dao.ControlStrategyTime.Ctx(ctx).Where(dao.ControlStrategyTime.Columns().StrategyId, req.StrategyId).
				Data(dao.ControlStrategyTime.Columns().DeletedAt, gtime.Now()).Update()
			if err != nil {
				glog.Error(ctx, "update strategy_time table err: ", err)
				return err
			}
			_, err = dao.ControlStrategyCondition.Ctx(ctx).
				Where(dao.ControlStrategyCondition.Columns().StrategyId, req.StrategyId).
				Delete()
			if err != nil {
				glog.Error(ctx, "update strategy_time table err: ", err)
				return err
			}
		}
		if len(strategyTimeList) > 0 {
			_, err = dao.ControlStrategyTime.Ctx(ctx).Data(strategyTimeList).Insert()
			if err != nil {
				glog.Error(ctx, "insert strategy_time table err: ", err)
				return err
			}
		}

		if req.RepeatMode == 6 {
			// 增加前置条件
			rand.Seed(uint64(gtime.Now().UnixNano()))
			condition := &entity.ControlStrategyCondition{
				Id:               uuid.NewString(),
				StrategyId:       req.StrategyId,
				ExecuteFrequency: int(req.Conditions.ExecuteFrequency),
				Preconditions:    gconv.String(gconv.Maps(req.Conditions.Preconditions)),
				JudgingCondition: gconv.Int(req.Conditions.JudgingCondition),
			}
			_, err = dao.ControlStrategyCondition.Ctx(ctx).Save(condition)
			if err != nil {
				glog.Error(ctx, "insert strategy pre condition err:%v", err)
				return err
			}
		}

		return nil
	})

	if err != nil {
		return
	}

	// 初始化策略定时任务
	if isExit {
		message.UpdateStrategy(ctx, map[string]string{"type": "update", "strategyId": req.StrategyId})
	} else {
		message.UpdateStrategy(ctx, map[string]string{"type": "create", "strategyId": req.StrategyId})
	}
	return
}

func Strategy() *sStrategy {
	return &sStrategy{}
}

// StrategySet 设置运行策略
func (s *sStrategy) StrategySet(ctx context.Context, req *v1.StrategySetReq) (res *v1.StrategySetRes, err error) {
	res = &v1.StrategySetRes{}

	strategy := &entity.ControlStrategy{
		StrategyId:    req.StrategyId,
		Name:          req.Name,
		ExecutionTime: gtime.New(req.ExecutionTime),
		PlanStart:     req.PlanStart,
		PlanEnd:       req.PlanEnd,
		Param:         req.Param,
		RepeatMode:    req.RepeatMode,
		PlanFrequency: req.PlanFrequency,
		CreatedAt:     gtime.Now(),
	}
	strategyUpdate := g.Map{
		dao.ControlStrategy.Columns().Name:          req.Name,
		dao.ControlStrategy.Columns().ExecutionTime: gtime.New(req.ExecutionTime),
		dao.ControlStrategy.Columns().PlanStart:     req.PlanStart,
		dao.ControlStrategy.Columns().PlanEnd:       req.PlanEnd,
		dao.ControlStrategy.Columns().Param:         req.Param,
		dao.ControlStrategy.Columns().RepeatMode:    req.RepeatMode,
		dao.ControlStrategy.Columns().PlanFrequency: req.PlanFrequency,
	}

	strategyTimeList := make([]*entity.ControlStrategyTime, 0)
	for _, list := range req.DayTimeList {
		strategyTimeList = append(strategyTimeList, &entity.ControlStrategyTime{
			StrategyId:   req.StrategyId,
			DayStartTime: list.DayStartTime,
			DayEndTime:   list.DayEndTime,
			StartType:    list.StartType,
			EndType:      list.EndType,
			CreatedAt:    gtime.Now(),
		})
	}
	isExit := false
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		exit, innerErr := dao.ControlStrategy.Ctx(ctx).Where(dao.ControlStrategy.Columns().StrategyId, req.StrategyId).Value(dao.ControlStrategy.Columns().CreatedAt)
		if innerErr != nil {
			return err
		}
		if exit.IsNil() {
			_, err = dao.ControlStrategy.Ctx(ctx).Data(strategy).Insert()
			if err != nil {
				glog.Error(ctx, "insert strategy table err: ", err)
				return err
			}
		} else {
			isExit = true
			_, err = dao.ControlStrategy.Ctx(ctx).Where(dao.ControlStrategy.Columns().StrategyId, req.StrategyId).Data(strategyUpdate).Update()
			if err != nil {
				glog.Error(ctx, "update strategy table err: ", err)
				return err
			}

			_, err = dao.ControlStrategyTime.Ctx(ctx).Where(dao.ControlStrategyTime.Columns().StrategyId, req.StrategyId).
				Data(dao.ControlStrategyTime.Columns().DeletedAt, gtime.Now()).Update()
			if err != nil {
				glog.Error(ctx, "update strategy_time table err: ", err)
				return err
			}
			_, err = dao.ControlStrategyCondition.Ctx(ctx).
				Where(dao.ControlStrategyCondition.Columns().StrategyId, req.StrategyId).
				Update(g.Map{
					dao.ControlStrategyCondition.Columns().ExecuteFrequency: req.Conditions.ExecuteFrequency,
					dao.ControlStrategyCondition.Columns().Preconditions:    gconv.String(gconv.Maps(req.Conditions.Preconditions)),
				})
			if err != nil {
				glog.Error(ctx, "update strategy_time table err: ", err)
				return err
			}
		}
		if len(strategyTimeList) > 0 {
			_, err = dao.ControlStrategyTime.Ctx(ctx).Data(strategyTimeList).Insert()
			if err != nil {
				glog.Error(ctx, "insert strategy_time table err: ", err)
				return err
			}
		}

		if req.RepeatMode == 6 {
			// 增加前置条件
			rand.Seed(uint64(gtime.Now().UnixNano()))
			condition := &entity.ControlStrategyCondition{
				Id:               uuid.NewString(),
				StrategyId:       req.StrategyId,
				ExecuteFrequency: int(req.Conditions.ExecuteFrequency),
				Preconditions:    gconv.String(gconv.Maps(req.Conditions.Preconditions)),
			}
			_, err = dao.ControlStrategyCondition.Ctx(ctx).Save(condition)
			if err != nil {
				glog.Error(ctx, "insert strategy pre condition err:%v", err)
				return err
			}
		}

		return nil
	})

	if err != nil {
		return
	}

	// 初始化策略定时任务
	if isExit {
		message.UpdateStrategy(ctx, map[string]string{"type": "update", "strategyId": req.StrategyId})
	} else {
		message.UpdateStrategy(ctx, map[string]string{"type": "create", "strategyId": req.StrategyId})
	}
	return
}

// StrategyDelete 删除运行策略
func (s *sStrategy) StrategyDelete(ctx context.Context, req *v1.StrategyDeleteReq) (res *v1.StrategyDeleteRes, err error) {
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		exit, err := dao.ControlStrategy.Ctx(ctx).Where(dao.ControlStrategy.Columns().StrategyId, req.StrategyId).Count()
		if err != nil {
			return err
		}
		if exit == 0 {
			err := gerror.New("策略不存在")
			return err
		}

		_, err = dao.ControlStrategy.Ctx(ctx).Where(dao.ControlStrategy.Columns().StrategyId, req.StrategyId).
			Data(g.Map{dao.ControlStrategy.Columns().DeletedAt: gtime.Now()}).Update()
		if err != nil {
			glog.Error(ctx, "delete strategy err: ", err)
			return err
		}
		_, err = dao.ControlStrategyTime.Ctx(ctx).Where(dao.ControlStrategyTime.Columns().StrategyId, req.StrategyId).
			Data(g.Map{dao.ControlStrategyTime.Columns().DeletedAt: gtime.Now()}).Update()
		if err != nil {
			glog.Error(ctx, "delete strategy_time err: ", err)
			return err
		}

		return nil
	})

	if err != nil {
		return
	}

	// 删除策略定时任务
	message.UpdateStrategy(ctx, map[string]string{"type": "delete", "strategyId": req.StrategyId})
	return
}

// StrategyStatus 修改启用状态
func (s sStrategy) StrategyStatus(ctx context.Context, req *v1.StrategyStatusReq) (res *v1.StrategyStatusRes, err error) {
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		exit, err := dao.ControlStrategy.Ctx(ctx).Where(dao.ControlStrategy.Columns().StrategyId, req.StrategyId).Count()
		if err != nil {
			return err
		}
		if exit == 0 {
			err := gerror.New("策略不存在")
			return err
		}

		_, err = dao.ControlStrategy.Ctx(ctx).Where(dao.ControlStrategy.Columns().StrategyId, req.StrategyId).
			Data(g.Map{dao.ControlStrategy.Columns().Status: req.Status}).Update()
		if err != nil {
			glog.Error(ctx, "update status strategy table err: ", err)
			return err
		}

		return nil
	})
	if err != nil {
		return
	}
	// 修改策略定时任务
	message.UpdateStrategy(ctx, map[string]string{"type": "update", "strategyId": req.StrategyId})
	return
}

// StrategyDevice 关联设备
func (s sStrategy) StrategyDevice(ctx context.Context, req *v1.StrategyDeviceReq) (res *v1.StrategyDeviceRes, err error) {
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		exit, err := dao.ControlStrategy.Ctx(ctx).Where(dao.ControlStrategy.Columns().StrategyId, req.StrategyId).Count()
		if err != nil {
			return err
		}
		if exit == 0 {
			err := gerror.New("策略不存在")
			return err
		}

		_, err = dao.ControlStrategy.Ctx(ctx).Where(dao.ControlStrategy.Columns().StrategyId, req.StrategyId).
			Data(dao.ControlStrategy.Columns().Device, req.DeviceList).Update()
		if err != nil {
			glog.Error(ctx, "Update Strategy device data err: ", err)
			return err
		}

		return nil
	})
	if err != nil {
		return
	}
	// 策略关联设备更新
	message.UpdateStrategy(ctx, map[string]string{"type": "update", "strategyId": req.StrategyId})
	return
}
