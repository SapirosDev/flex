package types

import (
	"encoding/json"
	"strconv"
)

type Uint uint

func (i *Uint) UnmarshalJSON(data []byte) error {
	if len(data) == 0 || string(data) == "null" {
		*i = 0
		return nil
	}

	if data[0] != '"' || data[len(data)-1] != '"' {
		var val uint
		if err := json.Unmarshal(data, &val); err != nil {
			return err
		}
		*i = Uint(val)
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

	// Convert the string to an unsigned integer
	if val, err := strconv.ParseUint(strValue, 10, 0); err == nil {
		*i = Uint(val)
	} else {
		return err
	}

	return nil
}

type Uint8 uint8

func (i *Uint8) UnmarshalJSON(data []byte) error {
	if len(data) == 0 || string(data) == "null" {
		*i = 0
		return nil
	}

	if data[0] != '"' || data[len(data)-1] != '"' {
		var val uint8
		if err := json.Unmarshal(data, &val); err != nil {
			return err
		}
		*i = Uint8(val)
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

	// Convert the string to an unsigned integer
	if val, err := strconv.ParseUint(strValue, 10, 8); err == nil {
		*i = Uint8(val)
	} else {
		return err
	}

	return nil
}

type Uint16 uint16

func (i *Uint16) UnmarshalJSON(data []byte) error {
	if len(data) == 0 || string(data) == "null" {
		*i = 0
		return nil
	}

	if data[0] != '"' || data[len(data)-1] != '"' {
		var val uint16
		if err := json.Unmarshal(data, &val); err != nil {
			return err
		}
		*i = Uint16(val)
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

	// Convert the string to an unsigned integer
	if val, err := strconv.ParseUint(strValue, 10, 16); err == nil {
		*i = Uint16(val)
	} else {
		return err
	}

	return nil
}

type Uint32 uint32

func (i *Uint32) UnmarshalJSON(data []byte) error {
	if len(data) == 0 || string(data) == "null" {
		*i = 0
		return nil
	}

	if data[0] != '"' || data[len(data)-1] != '"' {
		var val uint32
		if err := json.Unmarshal(data, &val); err != nil {
			return err
		}
		*i = Uint32(val)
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

	// Convert the string to an unsigned integer
	if val, err := strconv.ParseUint(strValue, 10, 32); err == nil {
		*i = Uint32(val)
	} else {
		return err
	}

	return nil
}

type Uint64 uint64

func (i *Uint64) UnmarshalJSON(data []byte) error {
	if len(data) == 0 || string(data) == "null" {
		*i = 0
		return nil
	}

	if data[0] != '"' || data[len(data)-1] != '"' {
		var val uint64
		if err := json.Unmarshal(data, &val); err != nil {
			return err
		}
		*i = Uint64(val)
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

	// Convert the string to an unsigned integer
	if val, err := strconv.ParseUint(strValue, 10, 64); err == nil {
		*i = Uint64(val)
	} else {
		return err
	}

	return nil
}
