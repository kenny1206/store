package service

import (
	"context"
	"github.com/transaction-wg/seata-golang/pkg/client/tm"
	"store/internal/order/application/cqe"
	"store/internal/order/domain/entity"
)

var methodTransactionInfo = make(map[string]*tm.TransactionInfo)

type ProxyService struct {
	*Service
	EnableTX      bool
	TXCreateOrder func(ctx context.Context, cmd *cqe.CreateOrderCommand) (*entity.Order, error)
}

func NewProxy(s *Service, enableTX bool) *ProxyService {
	proxy := &ProxyService{}
	proxy.Service = s
	proxy.EnableTX = enableTX
	tm.Implement(proxy)
	return proxy
}

func init() {
	methodTransactionInfo["TXCreateOrder"] = &tm.TransactionInfo{
		TimeOut:     60000000,
		Name:        "TXCreateOrder",
		Propagation: tm.REQUIRED,
	}
}

func (svc *ProxyService) GetProxyService() interface{} {
	return svc.Service
}

func (svc *ProxyService) GetMethodTransactionInfo(methodName string) *tm.TransactionInfo {
	return methodTransactionInfo[methodName]
}

func (svc *ProxyService) CreateOrder(ctx context.Context, cmd *cqe.CreateOrderCommand) (*entity.Order, error) {
	if !svc.EnableTX {
		return svc.Service.TXCreateOrder(ctx, cmd)
	}
	return svc.TXCreateOrder(ctx, cmd)
}
