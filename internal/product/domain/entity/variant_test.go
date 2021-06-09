package entity

import "testing"

func TestVariant_Allocate(t *testing.T) {
	type fields struct {
		ID    uint
		Stock int32
	}
	type args struct {
		stock int32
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
				ID:    1,
				Stock: 10,
			},
			args: args{stock: 5},
		},
		{
			name: "Out of stock",
			fields: fields{
				ID:    1,
				Stock: 10,
			},
			args: args{stock: 15},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := &Variant{
				ID:    tt.fields.ID,
				Stock: tt.fields.Stock,
			}
			if err := v.Allocate(tt.args.stock); (err != nil) != tt.wantErr {
				t.Errorf("Allocate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
