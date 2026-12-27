package user_action

import (
	"pirate-wars/internal/entities"
)

type UserActionExamine struct {
	id    int
	list  entities.ViewableEntities
	index int
}

func Examine() UserActionExamine {
	return UserActionExamine{id: UserActionIdExamine, list: []entities.ViewableEntity{}}
}

func (e *UserActionExamine) GetID() int {
	return e.id
}

func (e *UserActionExamine) Count() int {
	return len(e.list)
}

func (e *UserActionExamine) CurrentIndex() int {
	if len(e.list) == 0 {
		return 0
	}
	return e.index + 1
}

func (e *UserActionExamine) GetFocusedEntity() entities.ViewableEntity {
	if len(e.list) == 0 {
		return entities.NewEmptyViewableEntity()
	}
	return e.list[0]
}

func (e *UserActionExamine) FocusLeft() {
	size := len(e.list)
	if size > 1 {
		e.list = append(entities.ViewableEntities{e.list[size-1]}, e.list[:size-1]...)
		e.index = (e.index - 1 + size) % size
	}
}

func (e *UserActionExamine) FocusRight() {
	size := len(e.list)
	if size > 1 {
		e.list = append(e.list[1:], e.list[0])
		e.index = (e.index + 1) % size
	}
}

func (e *UserActionExamine) AddItem(i entities.ViewableEntity) {
	e.list = append(e.list, i)
}
