package utils

import (
	"os"
	"time"

	"github.com/natefinch/lumberjack" // Lumberjack进行日志切割归档
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var (
	Logger        *zap.SugaredLogger
	Format        = "console"                                  //console 或 json
	Prefix        = "[测试日志]"                                   // 日志前缀
	Director      = "runtime/log"                              // 日志文件夹
	ShowLine      = true                                       //显示代码行
	EncodeLevel   = "CapitalLevelEncoder"                      // 编码级
	StacktraceKey = "stacktrace"                               // 栈名
	LogInConsole  = true                                       // 输出控制台
	MaxSize       = 1                                          //单个日志文件大小(MB)
	MaxAge        = 100                                        //日志存活时长(天)
	Compress      = false                                      //是否对旧日志文件进行压缩
	OutLogLevel   = []string{"info", "warn", "error", "debug"} //仅输出指定级别日志,如果为空则输出全部日志
)

type Zap struct {
	Director      string   `mapstructure:"director" json:"director"  yaml:"director"`                  // 日志文件夹
	OutLogLevel   []string `mapstructure:"out_log_level" json:"out_log_level" yaml:"out_log_level"`    // 输出级别
	Format        string   `mapstructure:"format" json:"format" yaml:"format"`                         // 输出
	Prefix        string   `mapstructure:"prefix" json:"prefix" yaml:"prefix"`                         // 日志前缀
	EncodeLevel   string   `mapstructure:"encode_level" json:"encode_level" yaml:"encode_level"`       // 编码级
	StacktraceKey string   `mapstructure:"stacktrace_key" json:"stacktrace_key" yaml:"stacktrace_key"` // 栈名
	LogInConsole  bool     `mapstructure:"log_in_console" json:"log_in_console" yaml:"log_in_console"` // 输出控制台
	ShowLine      bool     `mapstructure:"show_line" json:"show_line" yaml:"show_line"`                // 显示行
	MaxSize       int      `mapstructure:"max_size" json:"max_size" yaml:"max_size"`                   // 日志留存时间
	MaxAge        int      `mapstructure:"max_age" json:"max_age" yaml:"max_age"`                      // 日志留存时间
}

func InitLog() {
	Logger = InitLogger()
	defer Logger.Sync()
}
func InitLogger() *zap.SugaredLogger {
	debugWriteSyncer := getLogWriter("debug")
	infoWriteSyncer := getLogWriter("info")
	warnWriteSyncer := getLogWriter("warn")
	errorWriteSyncer := getLogWriter("error")
	dPanicWriteSyncer := getLogWriter("dpanic")
	panicWriteSyncer := getLogWriter("panic")
	fatalWriteSyncer := getLogWriter("fatal")

	encoder := getEncoderCore()
	debugLevel := zap.LevelEnablerFunc(func(lev zapcore.Level) bool {
		return lev == zap.DebugLevel && outputLogLevel("debug")
	})
	infoLevel := zap.LevelEnablerFunc(func(lev zapcore.Level) bool {
		return lev == zap.InfoLevel && outputLogLevel("info")
	})
	warnLevel := zap.LevelEnablerFunc(func(lev zapcore.Level) bool {
		return lev == zap.WarnLevel && outputLogLevel("warn")
	})
	errorLevel := zap.LevelEnablerFunc(func(lev zapcore.Level) bool {
		return lev == zap.ErrorLevel && outputLogLevel("error")
	})
	dPanicLevel := zap.LevelEnablerFunc(func(lev zapcore.Level) bool {
		return lev == zap.DPanicLevel && outputLogLevel("dpanic")
	})
	panicLevel := zap.LevelEnablerFunc(func(lev zapcore.Level) bool {
		return lev == zap.PanicLevel && outputLogLevel("panic")
	})
	fatalLevel := zap.LevelEnablerFunc(func(lev zapcore.Level) bool {
		return lev == zap.FatalLevel && outputLogLevel("fatal")
	})
	debugCore := zapcore.NewCore(encoder, debugWriteSyncer, debugLevel)
	infoCore := zapcore.NewCore(encoder, infoWriteSyncer, infoLevel)
	warnCore := zapcore.NewCore(encoder, warnWriteSyncer, warnLevel)
	errorCore := zapcore.NewCore(encoder, errorWriteSyncer, errorLevel)
	dPanicCore := zapcore.NewCore(encoder, dPanicWriteSyncer, dPanicLevel)
	panicCore := zapcore.NewCore(encoder, panicWriteSyncer, panicLevel)
	fatalCore := zapcore.NewCore(encoder, fatalWriteSyncer, fatalLevel)

	logger := zap.New(zapcore.NewTee(infoCore, debugCore, warnCore, errorCore, dPanicCore, panicCore, fatalCore))
	if ShowLine {
		logger = logger.WithOptions(zap.AddCaller())
	}
	return logger.Sugar()
}
func getEncoderCore() zapcore.Encoder {
	encoderConfig := zap.NewProductionEncoderConfig()
	encoderConfig.EncodeTime = CustomTimeEncoder
	encoderConfig.StacktraceKey = "stacktrace"
	switch {
	case EncodeLevel == "LowercaseLevelEncoder": // 小写编码器(默认)
		encoderConfig.EncodeLevel = zapcore.LowercaseLevelEncoder
	case EncodeLevel == "LowercaseColorLevelEncoder": // 小写编码器带颜色
		encoderConfig.EncodeLevel = zapcore.LowercaseColorLevelEncoder
	case EncodeLevel == "CapitalLevelEncoder": // 大写编码器
		encoderConfig.EncodeLevel = zapcore.CapitalLevelEncoder
	case EncodeLevel == "CapitalColorLevelEncoder": // 大写编码器带颜色
		encoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	default:
		encoderConfig.EncodeLevel = zapcore.LowercaseLevelEncoder
	}

	if Format == "json" {
		return zapcore.NewJSONEncoder(encoderConfig)
	}
	return zapcore.NewConsoleEncoder(encoderConfig)
}

func outputLogLevel(level string) bool {
	return isExist(level)
}

func isExist(key string) bool {
	if len(OutLogLevel) == 0 {
		return true
	}
	for _, v := range OutLogLevel {
		if v == key {
			return true
		}
	}
	return false
}

func getLogWriter(level string) zapcore.WriteSyncer {
	lumberJackLogger := &lumberjack.Logger{
		Filename: Director + "/" + level + "/" + "log.log",
		MaxSize:  MaxSize,
		MaxAge:   MaxAge,
		Compress: Compress,
	}
	if LogInConsole {
		return zapcore.NewMultiWriteSyncer(zapcore.AddSync(os.Stdout), zapcore.AddSync(lumberJackLogger))
	}

	return zapcore.AddSync(lumberJackLogger)
}

// 自定义日志输出时间格式
func CustomTimeEncoder(t time.Time, enc zapcore.PrimitiveArrayEncoder) {
	enc.AppendString(t.Format(Prefix + "2006/01/02 - 15:04:05.000"))
}
