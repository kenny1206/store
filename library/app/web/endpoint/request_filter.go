package endpoint

import (
	"context"
	"fmt"
	"github.com/go-kit/kit/endpoint"
	"google.golang.org/grpc/metadata"
	"reflect"
	"strconv"
)

type Field struct {
	ContextName string
	FieldName   string
	Required    bool
}

var UserFields = []Field{
	{"X-USER-VariantID", "UserID", true},
}

var XIDField = Field{
	ContextName: "XIDField",
	FieldName:   "XIDField",
}

func RequestFilter(fields ...Field) endpoint.Middleware {
	return func(next endpoint.Endpoint) endpoint.Endpoint {
		return func(ctx context.Context, request interface{}) (response interface{}, err error) {
			if fields == nil {
				fields = UserFields
			}
			value := reflect.Indirect(reflect.ValueOf(request))
			md, _ := metadata.FromIncomingContext(ctx)
			for _, v := range fields {
				c := md.Get(v.ContextName)
				if len(c) == 0 {
					if v.Required {
						return nil, fmt.Errorf("invalid %s, md: %v", v.ContextName, md)
					}
					continue
				}
				f := value.FieldByName(v.FieldName)
				if f.CanSet() {
					var err error
					switch f.Kind() {
					case reflect.String:
						f.SetString(c[0])
					case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
						i, e := strconv.ParseInt(c[0], 0, 64)
						err = e
						f.SetInt(i)
					case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
						i, e := strconv.ParseUint(c[0], 0, 64)
						err = e
						f.SetUint(i)
					case reflect.Float32, reflect.Float64:
						i, e := strconv.ParseFloat(c[0], 64)
						err = e
						f.SetFloat(i)
					case reflect.Bool:
						b, e := strconv.ParseBool(c[0])
						err = e
						f.SetBool(b)
					default:
						return nil, fmt.Errorf("unknow type: %T", f.Interface())
					}
					if err != nil {
						return nil, err
					}
				}
			}
			return next(ctx, request)
		}
	}
}
