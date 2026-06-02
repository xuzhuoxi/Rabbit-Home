package service

import (
	"fmt"
	"net/http"

	"github.com/xuzhuoxi/Rabbit-Home/core"
	"github.com/xuzhuoxi/Rabbit-Home/core/home"
	"github.com/xuzhuoxi/infra-go/logx"
)

// NewServiceUnlinkHandler returns the HTTP handler for instance unregister (/unlink).
// NewServiceUnlinkHandler 返回实例注销（/unlink）的 HTTP 处理器。
func NewServiceUnlinkHandler() http.Handler {
	return &serverUnlinkHandler{
		logPrefix: "[serverLinkHandler.ServeHTTP]",
		logger:    home.GlobalLogger}
}

type serverUnlinkHandler struct {
	logPrefix string
	logger    logx.ILogger
}

func (l *serverUnlinkHandler) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	// 验证数据模式与IP
	if !home.GlobalHomeConfig.InternalVerifier.VerifyPost(request) {
		return
	}
	if !home.GlobalHomeConfig.VerifyInternalIP(getClientIpAddr(request)) { // 验证是否内部IP
		return
	}

	// 提取数据
	unlinkInfo := &core.UnlinkInfo{}
	var err0 error
	if request.Method == http.MethodPost {
		err0 = loadValueFromPost(request, core.HttpKeyData, unlinkInfo)
	} else {
		err0 = loadValueFromGet(request, core.HttpKeyData, unlinkInfo)
	}
	if nil != err0 {
		warnInfo := fmt.Sprintf("%s Unlink Entity Fail: %v", l.logPrefix, err0)
		warnResponse(writer, http.StatusBadRequest, core.CodeParamError, warnInfo, l.logger)
		return
	}

	home.GlobalLock.Lock()
	defer home.GlobalLock.Unlock()

	// 查找实例
	if _, has := home.GlobalHomeServer.GetEntityById(unlinkInfo.Id); !has {
		warnInfo := fmt.Sprintf("%s Unlink Entity Fail: No such id='%s'", l.logPrefix, unlinkInfo.Id)
		warnResponse(writer, http.StatusBadRequest, core.CodeParamInvalid, warnInfo, l.logger)
		return
	}

	// 验证签名
	kv := home.GlobalHomeConfig.InternalVerifier.KeyVerifier
	var pass bool
	if kv.Enable {
		_, pass = home.GlobalHomeServer.GetHomeKeys().VerifyUnlinkSign(unlinkInfo)
		if !pass {
			warnInfo := fmt.Sprintf("%s Unlink Entity(%s) Fail: Key verify fail.", l.logPrefix, unlinkInfo.Id)
			warnResponse(writer, http.StatusBadRequest, core.CodeVerifyUnlinkSignFail, warnInfo, l.logger)
			return
		}
	}

	// 删除实例
	entity, ok := home.GlobalHomeServer.RemoveEntity(unlinkInfo.Id)
	if !ok || nil == entity {
		warnInfo := fmt.Sprintf("%s Unlink Entity(%s) fail! Entity is not exist!", l.logPrefix, unlinkInfo.Id)
		warnResponse(writer, http.StatusNotFound, core.CodeUnlinkEntityFail, warnInfo, l.logger)
		return
	}

	backInfo := &core.UnlinkBackInfo{Id: unlinkInfo.Id}
	sucResponse(writer, backInfo, nil, l.logger)
	l.logger.Infoln(l.logPrefix, "Unlink Entity Suc:", unlinkInfo.Id)
}
