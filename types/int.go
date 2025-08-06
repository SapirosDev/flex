package types

import (
	"encoding/json"
	"strconv"
)

type Int int

func (i *Int) UnmarshalJSON(data []byte) error {
	if len(data) == 0 || string(data) == "null" {
		*i = 0
		return nil
	}

	if data[0] != '"' || data[len(data)-1] != '"' {
		var val int
		if err := json.Unmarshal(data, &val); err != nil {
			return err
		}
		*i = Int(val)
		return nil
	}

	// Attempt to unmarshal the string as an integer
	var strValue string
	if err := json.Unmarshal(data, &strValue); err != nil {
		return err
	}

	if strValue == "" || strValue == "null" {
		*i = 0
		return nil
	}

	// Convert the string to an integer
	var intValue int64
	if val, err := strconv.ParseInt(strValue, 10, 64); err == nil {
		intValue = val
	} else {
		return err
	}

	*i = Int(intValue)
	return nil
}
