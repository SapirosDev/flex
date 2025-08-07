package types

type Int int

func (i *Int) UnmarshalJSON(data []byte) error {
	return unmarshalIntegerFromJSON(data, (*int)(i), 0)
}

type Int8 int8

func (i *Int8) UnmarshalJSON(data []byte) error {
	return unmarshalIntegerFromJSON(data, (*int8)(i), 8)
}

type Int16 int16

func (i *Int16) UnmarshalJSON(data []byte) error {
	return unmarshalIntegerFromJSON(data, (*int16)(i), 16)
}

type Int32 int32

func (i *Int32) UnmarshalJSON(data []byte) error {
	return unmarshalIntegerFromJSON(data, (*int32)(i), 32)
}

type Int64 int64

func (i *Int64) UnmarshalJSON(data []byte) error {
	return unmarshalIntegerFromJSON(data, (*int64)(i), 64)
}
