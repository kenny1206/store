package service

import (
	"context"
	"github.com/golang/mock/gomock"
	"os"
	"store/internal/product/application/cqe"
	"store/internal/product/domain/entity"
	"store/internal/product/domain/repository"
	"store/internal/product/domain/service"
	"store/internal/product/infrastructure/repository/mock_repository"
	"store/library/log"
	"testing"
)

var l *log.Logger
var ds *service.Service

func TestMain(m *testing.M) {
	l, _ = log.New(true)
	ds, _ = service.New()
	os.Exit(m.Run())
}
func TestService_AllocateInventory(t *testing.T) {
	ctrl := gomock.NewController(t)
	repo := mock_repository.NewMockRepository(ctrl)
	va := &entity.Variant{
		ID:    1,
		Stock: 5,
	}
	vas := []*entity.Variant{va}
	repo.EXPECT().SaveVariants(gomock.Any(), gomock.Eq(vas)).Return(nil).AnyTimes()
	repo.EXPECT().FindVariants(gomock.Any(), gomock.Any()).Return(vas, nil).AnyTimes()
	type fields struct {
		l    *log.Logger
		repo repository.Repository
		ds   *service.Service
	}
	type args struct {
		ctx context.Context
		cmd *cqe.AllocateInventoryCommand
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		wantErr bool
	}{
		{
			name: "Success",
			fields: fields{
				l:    l,
				repo: repo,
				ds:   ds,
			},
			args: args{
				ctx: context.Background(),
				cmd: &cqe.AllocateInventoryCommand{
					Inventories: []*cqe.Inventory{
						{
							VariantID: 1,
							Quantity:  2,
						},
					},
				},
			},
			wantErr: false,
		},
		{
			name: "not enough",
			fields: fields{
				l:    l,
				repo: repo,
				ds:   ds,
			},
			args: args{
				ctx: context.Background(),
				cmd: &cqe.AllocateInventoryCommand{
					Inventories: []*cqe.Inventory{
						{
							VariantID: 1,
							Quantity:  10,
						},
					},
				},
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &Service{
				l:    tt.fields.l,
				repo: tt.fields.repo,
				ds:   tt.fields.ds,
			}
			if err := s.AllocateInventory(tt.args.ctx, tt.args.cmd); (err != nil) != tt.wantErr {
				t.Errorf("AllocateInventory() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
