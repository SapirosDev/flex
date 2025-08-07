package types

type Uint uint

func (i *Uint) UnmarshalJSON(data []byte) error {
	return unmarshalUintegerFromJSON(data, (*uint)(i), 0)
}

type Uint8 uint8

func (i *Uint8) UnmarshalJSON(data []byte) error {
	return unmarshalUintegerFromJSON(data, (*uint8)(i), 8)
}

type Uint16 uint16

func (i *Uint16) UnmarshalJSON(data []byte) error {
	return unmarshalUintegerFromJSON(data, (*uint16)(i), 16)
}

type Uint32 uint32

func (i *Uint32) UnmarshalJSON(data []byte) error {
	return unmarshalUintegerFromJSON(data, (*uint32)(i), 32)
}

type Uint64 uint64

func (i *Uint64) UnmarshalJSON(data []byte) error {
	return unmarshalUintegerFromJSON(data, (*uint64)(i), 64)
}
