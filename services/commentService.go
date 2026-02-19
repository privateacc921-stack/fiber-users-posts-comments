package services

import (
	"database/sql"
	"errors"
	"go-lang/database"
	"go-lang/models"
)

var comms = []models.Comments{
	{ID: 1, Comment: "kemvkek", UserID: 1, PostID: 1},
	{ID: 2, Comment: "pwkckroi", UserID: 2, PostID: 11},
}

func GetComments() ([]models.Comments, error) {
	rows, err := database.DB.Query("SELECT id, comment, user_id, post_id FROM comments")

	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var comms []models.Comments

	for rows.Next() {
		var comm models.Comments
		if err := rows.Scan(&comm.ID, &comm.Comment, &comm.UserID, &comm.PostID); err != nil {
			return nil, err
		}

		comms = append(comms, comm)
	}

	return comms, nil
}

func GetCommentID(id int) (models.Comments, error) {
	var comm models.Comments

	err := database.DB.QueryRow(
		"SELECT  id, comment, user_id, post_id FROM comments WHERE id = $1",
		id,
	).Scan(&comm.ID, &comm.Comment, &comm.UserID, &comm.PostID)

	if err == sql.ErrNoRows {
		return models.Comments{}, errors.New("comment not found")
	}

	if err != nil {
		return models.Comments{}, err
	}

	return comm, nil
}

func GetCommentByPost(PostID int) ([]models.Comments, error) {
	rows, err := database.DB.Query(
		"SELECT  id, comment, user_id, post_id FROM comments WHERE post_id = $1",
		PostID,
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var comms []models.Comments
	for rows.Next() {
		var comm models.Comments
		if err := rows.Scan(&comm.ID, &comm.Comment, &comm.UserID, &comm.PostID); err != nil {
			return nil, err
		}

		comms = append(comms, comm)
	}

	return comms, nil
}

func CreateComment(comm models.Comments) (models.Comments, error) {
	err := database.DB.QueryRow(
		"INSERT INTO comments (comment,user_id, post_id) VALUES ($1, $2, $3) RETURNING id",
		comm.Comment,
		comm.UserID,
		comm.PostID,
	).Scan(&comm.ID)

	if err != nil {
		return models.Comments{}, err
	}

	return comm, nil
}

func DeleteComment(id int) error {
	result, err := database.DB.Exec(
		"DELETE FROM comments WHERE id = $1",
		id,
	)
	if err != nil {
		return err
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return errors.New("comment not found")
	}

	return nil
}

func ReplaceComment(id int, updated models.Comments) (models.Comments, error) {
	result, err := database.DB.Exec(
		"UPDATE comments SET comment = $1, user_id = $2, post_id =$3 Where id = $4",
		updated.Comment,
		updated.UserID,
		updated.PostID,
		id,
	)

	if err != nil {
		return models.Comments{}, err
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return models.Comments{}, errors.New("comment not found")
	}

	updated.ID = id
	return updated, nil
}

func UpdateComment(id int, data map[string]interface{}) (models.Comments, error) {
	var comments string
	var user_id int
	var post_id int

	if v, ok := data["comment"].(string); ok {
		comments = v
	}
	if v, ok := data["user_id"].(float64); ok {
		user_id = int(v)
	}
	if v, ok := data["post_id"].(float64); ok {
		post_id = int(v)
	}

	var updated models.Comments

	err := database.DB.QueryRow(
		"UPDATE comments SET comment = $1, user_id = $2, post_id =$3 Where id = $4 RETURNING id, comment, user_id, post_id",
		comments,
		user_id,
		post_id,
		id,
	).Scan(&updated.ID, &updated.Comment, &updated.UserID, &updated.PostID)

	if err != nil {
		return models.Comments{}, errors.New("comment not found")
	}

	return updated, nil
}
