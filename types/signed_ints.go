package types

import (
	"encoding/json"
	"strconv"
)

type Int8 int8

func (i *Int8) UnmarshalJSON(data []byte) error {
	if len(data) == 0 || string(data) == "null" {
		*i = 0
		return nil
	}

	if data[0] != '"' || data[len(data)-1] != '"' {
		var val int8
		if err := json.Unmarshal(data, &val); err != nil {
			return err
		}
		*i = Int8(val)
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
	if val, err := strconv.ParseInt(strValue, 10, 8); err == nil {
		*i = Int8(val)
	} else {
		return err
	}

	return nil
}

type Int16 int16

func (i *Int16) UnmarshalJSON(data []byte) error {
	if len(data) == 0 || string(data) == "null" {
		*i = 0
		return nil
	}

	if data[0] != '"' || data[len(data)-1] != '"' {
		var val int16
		if err := json.Unmarshal(data, &val); err != nil {
			return err
		}
		*i = Int16(val)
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
	if val, err := strconv.ParseInt(strValue, 10, 16); err == nil {
		*i = Int16(val)
	} else {
		return err
	}

	return nil
}

type Int32 int32

func (i *Int32) UnmarshalJSON(data []byte) error {
	if len(data) == 0 || string(data) == "null" {
		*i = 0
		return nil
	}

	if data[0] != '"' || data[len(data)-1] != '"' {
		var val int32
		if err := json.Unmarshal(data, &val); err != nil {
			return err
		}
		*i = Int32(val)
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
	if val, err := strconv.ParseInt(strValue, 10, 32); err == nil {
		*i = Int32(val)
	} else {
		return err
	}

	return nil
}

type Int64 int64

func (i *Int64) UnmarshalJSON(data []byte) error {
	if len(data) == 0 || string(data) == "null" {
		*i = 0
		return nil
	}

	if data[0] != '"' || data[len(data)-1] != '"' {
		var val int64
		if err := json.Unmarshal(data, &val); err != nil {
			return err
		}
		*i = Int64(val)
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
	if val, err := strconv.ParseInt(strValue, 10, 64); err == nil {
		*i = Int64(val)
	} else {
		return err
	}

	return nil
}
