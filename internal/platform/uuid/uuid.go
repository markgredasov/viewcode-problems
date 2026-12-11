package uuidgenerator

import "uuid"

type UuidGenerator struct{}

func New() *UuidGenerator {
	return &UuidGenerator{}
}

func (u *UuidGenerator) NewID() uuid.UUID {
	return uuid.New()
}

func (u *UuidGenerator) Parse(str string) (uuid.UUID, error) {
	return uuid.Parse(str)
}
