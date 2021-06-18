package data_mapper

import "github.com/mitchellh/mapstructure"

type BeforeMap interface {
	BeforeMap() error
}

type AfterMap interface {
	AfterMap() error
}

func AutoMap(src interface{}, dest interface{}) error {
	if bm, ok := src.(BeforeMap); ok {
		err := bm.BeforeMap()
		if err != nil {
			return err
		}
	}
	err := mapstructure.Decode(src, dest)
	if err != nil {
		return err
	}
	if am, ok := dest.(AfterMap); ok {
		return am.AfterMap()
	}
	return nil
}
