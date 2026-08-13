// Package logx 统一日志封装：zap + lumberjack 轮转。
// 替代原各 agent 中 glog / beego / 标准 log 混用的局面。
package logx

import (
	"os"
	"strings"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

// Config 日志配置，对应各服务配置文件中的 log 段。
type Config struct {
	Level      string // DEBU/INFO/NOTI/WARN/ERRO/CRIT（兼容原 glog 级别名）
	Path       string // 日志目录（为空则只输出 stdout）
	File       string // 日志文件名
	RotateSize string // 单个文件大小，如 1MB / 100MB
	MaxBackups int    // 保留文件数
}

var (
	// L 全局默认 logger，使用前先 Init（或在子命令启动时替换）。
	L *zap.Logger = zap.NewNop()
	// S 便捷的 sugar logger。
	S *zap.SugaredLogger = L.Sugar()
)

// Init 初始化全局 logger。level 支持 debug/info/warn/error 及旧式 DEBU/INFO/NOTI/WARN/ERRO/CRIT/FATA。
func Init(cfg Config) *zap.Logger {
	level := parseLevel(cfg.Level)
	encoder := zapcore.NewConsoleEncoder(zapcore.EncoderConfig{
		TimeKey:        "time",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.CapitalLevelEncoder,
		EncodeTime:     zapcore.TimeEncoderOfLayout("2006-01-02 15:04:05.000"),
		EncodeDuration: zapcore.SecondsDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	})

	var cores []zapcore.Core
	if cfg.Path == "" {
		// 仅控制台
		cores = append(cores, zapcore.NewCore(encoder, zapcore.AddSync(os.Stdout), level))
	} else {
		// 文件轮转 + 控制台
		writer := &lumberjack.Logger{
			Filename:   joinPath(cfg.Path, cfg.File),
			MaxSize:    parseSizeMB(cfg.RotateSize),
			MaxBackups: cfg.MaxBackups,
			MaxAge:     30,
			LocalTime:  true,
		}
		cores = append(cores,
			zapcore.NewCore(encoder, zapcore.AddSync(writer), level),
			zapcore.NewCore(encoder, zapcore.AddSync(os.Stdout), level),
		)
	}

	L = zap.New(zapcore.NewTee(cores...), zap.AddCaller(), zap.AddCallerSkip(0))
	S = L.Sugar()
	return L
}

func parseLevel(s string) zapcore.Level {
	switch strings.ToUpper(strings.TrimSpace(s)) {
	case "DEBU", "DEBUG", "TRAC":
		return zapcore.DebugLevel
	case "INFO", "NOTI":
		return zapcore.InfoLevel
	case "WARN", "WARNI":
		return zapcore.WarnLevel
	case "ERRO", "ERROR":
		return zapcore.ErrorLevel
	case "CRIT", "FATA", "PANI":
		return zapcore.FatalLevel
	default:
		return zapcore.InfoLevel
	}
}

func parseSizeMB(s string) int {
	s = strings.ToUpper(strings.TrimSpace(s))
	if strings.HasSuffix(s, "MB") {
		return atoiOr(strings.TrimSuffix(s, "MB"), 10)
	}
	if strings.HasSuffix(s, "GB") {
		return atoiOr(strings.TrimSuffix(s, "GB"), 10) * 1024
	}
	return atoiOr(s, 10)
}

func atoiOr(s string, def int) int {
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			return def
		}
		n = n*10 + int(c-'0')
	}
	if n == 0 {
		return def
	}
	return n
}

func joinPath(dir, file string) string {
	if file == "" {
		file = "app.log"
	}
	if strings.HasSuffix(dir, "/") || strings.HasSuffix(dir, "\\") {
		return dir + file
	}
	return dir + "/" + file
}
