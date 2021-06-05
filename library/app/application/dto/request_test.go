package dto

import "testing"

func TestPagination_Verify(t *testing.T) {
	type fields struct {
		Data  interface{}
		Total int32
	}
	tests := []struct {
		name    string
		fields  fields
		wantErr bool
	}{
		{
			name: "Success",
			fields: fields{
				Data:  []int32{1, 2},
				Total: 2,
			},
			wantErr: false,
		},
		{
			name: "Failed",
			fields: fields{
				Data:  1,
				Total: 2,
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := &Pagination{
				Data:  tt.fields.Data,
				Total: tt.fields.Total,
			}
			if err := r.Verify(); (err != nil) != tt.wantErr {
				t.Errorf("Verify() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
