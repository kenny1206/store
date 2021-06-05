package service

import (
	"github.com/transaction-wg/seata-golang/pkg/client/tm"
)

var methodTransactionInfo = make(map[string]*tm.TransactionInfo)

type ProxyService struct {
	Service
}

func NewProxy(s Service) *ProxyService {
	proxy := &ProxyService{s,
	}
	tm.Implement(proxy)
	return proxy
}

func init() {
	//methodTransactionInfo["TxAddAdmin"] = &tm.TransactionInfo{
	//	TimeOut:     60000000,
	//	Name:        "TxAddAdmin",
	//	Propagation: tm.REQUIRED,
	//}
}

func (svc *ProxyService) GetProxyService() interface{} {
	return svc.Service
}

func (svc *ProxyService) GetMethodTransactionInfo(methodName string) *tm.TransactionInfo {
	return methodTransactionInfo[methodName]
}
