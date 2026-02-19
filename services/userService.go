package services

import (
	"database/sql"
	"errors"
	"go-lang/database"
	"go-lang/models"
)

var users = []models.User{
	{ID: 1, Name: "Anna", Age: 25},
	{ID: 2, Name: "Max", Age: 30},
}

func GetUsers() ([]models.User, error) {
	rows, err := database.DB.Query("SELECT id, name, age FROM users")

	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var users []models.User

	for rows.Next() {
		var user models.User
		if err := rows.Scan(&user.ID, &user.Name, &user.Age); err != nil {
			return nil, err
		}

		users = append(users, user)
	}

	return users, nil
}

func GetUserID(id int) (models.User, error) {
	var user models.User

	err := database.DB.QueryRow(
		"SELECT  id, name, age FROM users WHERE id = $1",
		id,
	).Scan(&user.ID, &user.Name, &user.Age)

	if err == sql.ErrNoRows {
		return models.User{}, errors.New("user not found")
	}

	if err != nil {
		return models.User{}, err
	}

	return user, nil
}

func CreateUser(user models.User) (models.User, error) {
	err := database.DB.QueryRow(
		"INSERT INTO users (name,age) VALUES ($1, $2) RETURNING id",
		user.Name,
		user.Age,
	).Scan(&user.ID)

	if err != nil {
		return models.User{}, err
	}

	return user, nil
}

func DeleteUser(id int) error {
	result, err := database.DB.Exec(
		"DELETE FROM users WHERE id = $1",
		id,
	)
	if err != nil {
		return err
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return errors.New("user not found")
	}

	return nil
}

func ReplaceUser(id int, updated models.User) (models.User, error) {
	result, err := database.DB.Exec(
		"UPDATE users SET name = $1, age = $2 Where id = $3",
		updated.Name,
		updated.Age,
		id,
	)

	if err != nil {
		return models.User{}, err
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return models.User{}, errors.New("user not found")
	}

	updated.ID = id
	return updated, nil
}

func UpdateUser(id int, data map[string]interface{}) (models.User, error) {
	var name string
	var age int

	if v, ok := data["name"].(string); ok {
		name = v
	}

	if v, ok := data["age"].(float64); ok {
		age = int(v)
	}

	var updated models.User

	err := database.DB.QueryRow(
		"UPDATE users SET name = $1, age = $2 WHERE id = $3 RETURNING id, name, age",
		name,
		age,
		id,
	).Scan(&updated.ID, &updated.Name, &updated.Age)

	if err != nil {
		return models.User{}, errors.New("user not found")
	}

	return updated, nil
}
