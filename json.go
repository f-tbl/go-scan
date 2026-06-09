package goscan

import (
	"encoding/json"
)

func ScanJSON[T any](data []byte) (T, error) {
	var input T
	if err := json.Unmarshal(data, &input); err != nil {
		return input, err
	}

	return input, nil
}
