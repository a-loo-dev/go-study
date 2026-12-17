package main

type User interface {
	GetUsername() string
	HasPermission(permission string) bool
	GetRole() string
}

type BasicUser struct {
	username    string
	permissions map[string]struct{}
}

func NewBasicUser(username string) *BasicUser {
	bu := BasicUser{
		username:    username,
		permissions: make(map[string]struct{}),
	}

	bu.permissions["read"] = struct{}{}

	return &bu
}

func (bu BasicUser) GetUsername() string {
	return bu.username
}

func (bu BasicUser) GetRole() string {
	return "BasicUser"
}

func (bu BasicUser) HasPermission(permission string) bool {
	_, ok := bu.permissions[permission]
	return ok

}

type Moderator struct {
	*BasicUser
}

func NewModerator(username string) *Moderator {
	basic := NewBasicUser(username)

	m := Moderator{
		BasicUser: basic,
	}

	// работает фиелд промоушен, аналог наследования
	// поэтому можно не писать m.BasicUser.permissions,
	// а сразу сократить вот так:
	m.permissions["edit"] = struct{}{}
	m.permissions["ban_user"] = struct{}{}

	return &m
}

func (m Moderator) GetRole() string {
	return "Moderator"
}

type Admin struct {
	*Moderator
}

func NewAdmin(username string) *Admin {
	moderator := NewModerator(username)

	a := Admin{
		Moderator: moderator,
	}

	// аналогично, сквозной филд промоушен
	a.permissions["manage_roles"] = struct{}{}
	a.permissions["delete"] = struct{}{}

	return &a
}

func (a Admin) GetRole() string {
	return "Admin"
}
