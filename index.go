package main
import (
	"encoding/json"
	"net/http"
	"fmt"
	"reflect"
	"first-project/utils"
	"first-project/types"
)

func main() {
	http.HandleFunc("/", homeEndpoint)
	http.HandleFunc("/add", addUserEndpoint)
	http.HandleFunc("/edit", editUserEndpoint)

	var port = ":8080"
    fmt.Printf("Server starting on http://localhost%s\n", port)

	http.ListenAndServe(port, nil)
}

// Mock DB

var users = []types.User{
	{Id: 1, Name: "User", Age: 40}, 
	{Id: 2, Name: "Second", Age: 15},
}

// Validators 

func validateAddEditUser(user types.User, w http.ResponseWriter) bool {

	if (len(user.Name) < 2 || reflect.TypeOf(user.Name).String() != "string") {
		utils.ThrowBadRequest(w, "Введите имя")
		return false 
	}

	if (user.Age < 1) {
		utils.ThrowBadRequest(w, "Введите возраст")
		return false
	}

	return true
}

// Endpoints

func homeEndpoint(w http.ResponseWriter, r *http.Request) {

	if (!utils.CheckEndpoint(w, r, "GET")) {
		return
	}

	utils.SetJsonHeader(w)

	var response = types.HomeResponse{
		Users: users,
		Total: len(users),
	}

	json.NewEncoder(w).Encode(response)
}

func addUserEndpoint(w http.ResponseWriter, r *http.Request) {

	if (!utils.CheckEndpoint(w, r, "POST")) {
		return
	}

	utils.SetJsonHeader(w)

	var user types.User = utils.ConvertBody[types.User](r)

	if (!validateAddEditUser(user, w)) {
		return
	}
 
	user.Id = len(users)+1

	users = append(users, user)

	json.NewEncoder(w).Encode(user)

}

func editUserEndpoint(w http.ResponseWriter, r *http.Request) {
	if (!utils.CheckEndpoint(w, r, "PUT")) {
		return
	}

	utils.SetJsonHeader(w)

	var newUser types.User = utils.ConvertBody[types.User](r)

	if (newUser.Id < 1) {
		utils.ThrowBadRequest(w, "Пользователь не найден")
		return
	}
	
	if (!validateAddEditUser(newUser, w)) {
		return
	}
	
	var found = utils.FindByIdAndUpdate(users, newUser.Id, newUser)

	if (!found) {
		utils.ThrowBadRequest(w, "Пользователь не найден")
		return
	}

	json.NewEncoder(w).Encode(newUser)

}