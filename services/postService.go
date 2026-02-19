package services

import (
	"database/sql"
	"errors"
	"go-lang/database"
	"go-lang/models"
)

var posts = []models.Post{
	{ID: 1, Title: "Anna", Description: "dfghjk", UserID: 1},
	{ID: 2, Title: "Maxx", Description: "dfghjk", UserID: 2},
}

func GetPosts() ([]models.Post, error) {
	rows, err := database.DB.Query("SELECT id, title, description, user_id FROM posts")

	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var posts []models.Post

	for rows.Next() {
		var post models.Post
		if err := rows.Scan(&post.ID, &post.Title, &post.Description, &post.UserID); err != nil {
			return nil, err
		}

		posts = append(posts, post)
	}

	return posts, nil
}

func GetPostID(id int) (models.Post, error) {
	var post models.Post

	err := database.DB.QueryRow(
		"SELECT  id, title, description, user_id FROM posts WHERE id = $1",
		id,
	).Scan(&post.ID, &post.Title, &post.Description, &post.UserID)

	if err == sql.ErrNoRows {
		return models.Post{}, errors.New("post not found")
	}

	if err != nil {
		return models.Post{}, err
	}

	return post, nil
}

func GetPostByUser(UserID int) ([]models.Post, error) {
	rows, err := database.DB.Query(
		"SELECT  id, title, description, user_id FROM posts WHERE user_id = $1",
		UserID,
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var posts []models.Post
	for rows.Next() {
		var post models.Post
		if err := rows.Scan(&post.ID, &post.Title, &post.Description, &post.UserID); err != nil {
			return nil, err
		}

		posts = append(posts, post)
	}

	return posts, nil
}

func CreatePost(post models.Post) (models.Post, error) {
	err := database.DB.QueryRow(
		"INSERT INTO posts (title, description,user_id) VALUES ($1, $2, $3) RETURNING id",
		post.Title,
		post.Description,
		post.UserID,
	).Scan(&post.ID)

	if err != nil {
		return models.Post{}, err
	}

	return post, nil
}

func DeletePost(id int) error {
	result, err := database.DB.Exec(
		"DELETE FROM posts WHERE id = $1",
		id,
	)
	if err != nil {
		return err
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return errors.New("post not found")
	}

	return nil
}

func ReplacePost(id int, updated models.Post) (models.Post, error) {
	result, err := database.DB.Exec(
		"UPDATE posts SET title = $1, description = $2, user_id =$3 Where id = $4",
		updated.Title,
		updated.Description,
		updated.UserID,
		id,
	)

	if err != nil {
		return models.Post{}, err
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return models.Post{}, errors.New("post not found")
	}

	updated.ID = id
	return updated, nil
}

func UpdatePost(id int, data map[string]interface{}) (models.Post, error) {
	var title string
	var description string
	var user_id int

	if v, ok := data["title"].(string); ok {
		title = v
	}
	if v, ok := data["description"].(string); ok {
		description = v
	}
	if v, ok := data["user_id"].(float64); ok {
		user_id = int(v)
	}

	var updated models.Post

	err := database.DB.QueryRow(
		"UPDATE posts SET title = $1, description = $2, user_id = $3 WHERE id = $4 RETURNING id, title, description, user_id",
		title,
		description,
		user_id,
		id,
	).Scan(&updated.ID, &updated.Title, &updated.Description, &updated.UserID)

	if err != nil {
		return models.Post{}, errors.New("post not found")
	}

	return updated, nil
}
