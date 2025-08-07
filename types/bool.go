package types

type Bool bool

func (b *Bool) UnmarshalJSON(data []byte) error {
	return unmarshalBoolFromJSON(data, (*bool)(b))
}
