package data_mapper

import (
	"store/library/app/domain/primitive"
	"store/library/app/infrastructure/model"
	"testing"
)

func TestAutoMap(t *testing.T) {
	type args struct {
		src  interface{}
		dest interface{}
	}
	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		{
			name: "Success",
			args: args{
				src: &model.Pagination{
					PageSize: 10,
					Page:     1,
				},
				dest: &primitive.Pagination{
					PageSize: 10,
					Page:     1,
				},
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := AutoMap(tt.args.src, tt.args.dest); (err != nil) != tt.wantErr {
				t.Errorf("AutoMap() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func BenchmarkAutoMap(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = AutoMap(&model.Pagination{
			PageSize: 10,
			Page:     1,
		}, &primitive.Pagination{
			PageSize: 10,
			Page:     1,
		})
	}
}
