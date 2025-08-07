package types

type Float32 float32

func (f *Float32) UnmarshalJSON(data []byte) error {
	return unmarshalFloatFromJSON(data, (*float32)(f), 32)
}

type Float64 float64

func (f *Float64) UnmarshalJSON(data []byte) error {
	return unmarshalFloatFromJSON(data, (*float64)(f), 64)
}
