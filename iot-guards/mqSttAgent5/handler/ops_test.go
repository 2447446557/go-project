package handler

import (
	"testing"
)

func TestOps(t *testing.T) {
	InitOps(ctx)
	t.Log(OpsCfg)
}
