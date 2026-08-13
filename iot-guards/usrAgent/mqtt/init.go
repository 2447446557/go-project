package mqtt

import (
	"context"
	"usrAgent/mqtt/local"
)

func Init(ctx context.Context) {
	local.InitLocal(ctx)
}
