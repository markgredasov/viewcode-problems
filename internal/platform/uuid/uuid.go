package uuidgenerator

import "uuid"

type UuidGenerator struct{}

func New() *UuidGenerator {
	return &UuidGenerator{}
}

func (u *UuidGenerator) NewID() uuid.UUID {
	return uuid.New()
}
