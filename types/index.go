package types

type User struct {
	Id int `json:"id"`
	Name string `json:"name"`
	Age int `json:"age"`
}

type HomeResponse struct {
	Users []User `json:"users"`
	Total int `json:"total"`
}

func (user User) GetId() int {
	return user.Id
}