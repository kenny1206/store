package transport

import (
	"encoding/json"
)

func JsonCoder(e interface{}, d interface{}) error {
	b, err := json.Marshal(e)
	if err != nil {
		return err
	}
	err = json.Unmarshal(b, d)
	return err
}
