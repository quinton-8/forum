package database

import (
	"database/sql"
	"forum/internal/models"
)

func (s *service) CreatePost(userID string, title, content string, categoryIDs []int) (int, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	query := `INSERT INTO posts (user_id, title, content) VALUES (?, ?, ?)`
	result, err := tx.Exec(query, userID, title, content)
	if err != nil {
		return 0, err
	}

	postID, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	for _, catID := range categoryIDs {
		_, err := tx.Exec(`INSERT INTO post_categories (post_id, category_id) VALUES (?, ?)`, postID, catID)
		if err != nil {
			return 0, err
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	return int(postID), nil
}

func (s *service) GetAllPosts() ([]models.Post, error) {
	query := `
	SELECT 
		p.id, p.user_id, u.username, p.title, p.content, p.created_at,
		(SELECT COUNT(*) FROM post_reactions WHERE post_id = p.id AND type = 'like') as likes,
		(SELECT COUNT(*) FROM post_reactions WHERE post_id = p.id AND type = 'dislike') as dislikes
	FROM posts p
	JOIN users u ON p.user_id = u.id
	ORDER BY p.created_at DESC`

	rows, err := s.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return s.scanPosts(rows)
}

func (s *service) GetPostByID(id int) (*models.Post, error) {
	query := `
	SELECT 
		p.id, p.user_id, u.username, p.title, p.content, p.created_at,
		(SELECT COUNT(*) FROM post_reactions WHERE post_id = p.id AND type = 'like') as likes,
		(SELECT COUNT(*) FROM post_reactions WHERE post_id = p.id AND type = 'dislike') as dislikes
	FROM posts p
	JOIN users u ON p.user_id = u.id
	WHERE p.id = ?`

	var p models.Post
	err := s.db.QueryRow(query, id).Scan(&p.ID, &p.UserID, &p.Username, &p.Title, &p.Content, &p.CreatedAt, &p.Likes, &p.Dislikes)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	categories, err := s.getPostCategories(p.ID)
	if err != nil {
		return nil, err
	}
	p.Categories = categories

	comments, err := s.GetCommentsByPostID(p.ID)
	if err != nil {
		return nil, err
	}
	p.Comments = comments

	return &p, nil
}

func (s *service) getPostCategories(postID int) ([]string, error) {
	query := `
	SELECT c.name 
	FROM categories c
	JOIN post_categories pc ON c.id = pc.category_id
	WHERE pc.post_id = ?`

	rows, err := s.db.Query(query, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		categories = append(categories, name)
	}
	return categories, nil
}

func (s *service) GetPostsByUserID(userID string) ([]models.Post, error) {
	query := `
	SELECT 
		p.id, p.user_id, u.username, p.title, p.content, p.created_at,
		(SELECT COUNT(*) FROM post_reactions WHERE post_id = p.id AND type = 'like') as likes,
		(SELECT COUNT(*) FROM post_reactions WHERE post_id = p.id AND type = 'dislike') as dislikes
	FROM posts p
	JOIN users u ON p.user_id = u.id
	WHERE p.user_id = ?
	ORDER BY p.created_at DESC`

	rows, err := s.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return s.scanPosts(rows)
}

func (s *service) GetPostsByCategory(categoryID int) ([]models.Post, error) {
	query := `
	SELECT 
		p.id, p.user_id, u.username, p.title, p.content, p.created_at,
		(SELECT COUNT(*) FROM post_reactions WHERE post_id = p.id AND type = 'like') as likes,
		(SELECT COUNT(*) FROM post_reactions WHERE post_id = p.id AND type = 'dislike') as dislikes
	FROM posts p
	JOIN users u ON p.user_id = u.id
	JOIN post_categories pc ON p.id = pc.post_id
	WHERE pc.category_id = ?
	ORDER BY p.created_at DESC`

	rows, err := s.db.Query(query, categoryID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return s.scanPosts(rows)
}

func (s *service) GetLikedPostsByUserID(userID string) ([]models.Post, error) {
	query := `
	SELECT 
		p.id, p.user_id, u.username, p.title, p.content, p.created_at,
		(SELECT COUNT(*) FROM post_reactions WHERE post_id = p.id AND type = 'like') as likes,
		(SELECT COUNT(*) FROM post_reactions WHERE post_id = p.id AND type = 'dislike') as dislikes
	FROM posts p
	JOIN users u ON p.user_id = u.id
	JOIN post_reactions pr ON p.id = pr.post_id
	WHERE pr.user_id = ? AND pr.type = 'like'
	ORDER BY p.created_at DESC`

	rows, err := s.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return s.scanPosts(rows)
}

func (s *service) scanPosts(rows *sql.Rows) ([]models.Post, error) {
	var posts []models.Post
	for rows.Next() {
		var p models.Post
		err := rows.Scan(&p.ID, &p.UserID, &p.Username, &p.Title, &p.Content, &p.CreatedAt, &p.Likes, &p.Dislikes)
		if err != nil {
			return nil, err
		}
		categories, err := s.getPostCategories(p.ID)
		if err != nil {
			return nil, err
		}
		p.Categories = categories
		posts = append(posts, p)
	}
	return posts, nil
}

func (s *service) CreateComment(postID int, userID string, content string) error {
	query := `INSERT INTO comments (post_id, user_id, content) VALUES (?, ?, ?)`
	_, err := s.db.Exec(query, postID, userID, content)
	return err
}

func (s *service) GetCommentsByPostID(postID int) ([]models.Comment, error) {
	query := `
	SELECT 
		c.id, c.post_id, c.user_id, u.username, c.content, c.created_at,
		(SELECT COUNT(*) FROM comment_reactions WHERE comment_id = c.id AND type = 'like') as likes,
		(SELECT COUNT(*) FROM comment_reactions WHERE comment_id = c.id AND type = 'dislike') as dislikes
	FROM comments c
	JOIN users u ON c.user_id = u.id
	WHERE c.post_id = ?
	ORDER BY c.created_at ASC`

	rows, err := s.db.Query(query, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []models.Comment
	for rows.Next() {
		var cm models.Comment
		err := rows.Scan(&cm.ID, &cm.PostID, &cm.UserID, &cm.Username, &cm.Content, &cm.CreatedAt, &cm.Likes, &cm.Dislikes)
		if err != nil {
			return nil, err
		}
		comments = append(comments, cm)
	}
	return comments, nil
}

func (s *service) GetCommentByID(id int) (*models.Comment, error) {
	query := `
	SELECT 
		c.id, c.post_id, c.user_id, u.username, c.content, c.created_at,
		(SELECT COUNT(*) FROM comment_reactions WHERE comment_id = c.id AND type = 'like') as likes,
		(SELECT COUNT(*) FROM comment_reactions WHERE comment_id = c.id AND type = 'dislike') as dislikes
	FROM comments c
	JOIN users u ON c.user_id = u.id
	WHERE c.id = ?`

	var cm models.Comment
	err := s.db.QueryRow(query, id).Scan(&cm.ID, &cm.PostID, &cm.UserID, &cm.Username, &cm.Content, &cm.CreatedAt, &cm.Likes, &cm.Dislikes)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &cm, nil
}

func (s *service) TogglePostReaction(postID int, userID string, reactionType string) error {
	var existingType string
	query := `SELECT type FROM post_reactions WHERE post_id = ? AND user_id = ?`
	err := s.db.QueryRow(query, postID, userID).Scan(&existingType)

	if err == sql.ErrNoRows {
		_, err = s.db.Exec(`INSERT INTO post_reactions (post_id, user_id, type) VALUES (?, ?, ?)`, postID, userID, reactionType)
		return err
	} else if err != nil {
		return err
	}

	if existingType == reactionType {
		_, err = s.db.Exec(`DELETE FROM post_reactions WHERE post_id = ? AND user_id = ?`, postID, userID)
	} else {
		_, err = s.db.Exec(`UPDATE post_reactions SET type = ? WHERE post_id = ? AND user_id = ?`, reactionType, postID, userID)
	}
	return err
}

func (s *service) ToggleCommentReaction(commentID int, userID string, reactionType string) error {
	var existingType string
	query := `SELECT type FROM comment_reactions WHERE comment_id = ? AND user_id = ?`
	err := s.db.QueryRow(query, commentID, userID).Scan(&existingType)

	if err == sql.ErrNoRows {
		_, err = s.db.Exec(`INSERT INTO comment_reactions (comment_id, user_id, type) VALUES (?, ?, ?)`, commentID, userID, reactionType)
		return err
	} else if err != nil {
		return err
	}

	if existingType == reactionType {
		_, err = s.db.Exec(`DELETE FROM comment_reactions WHERE comment_id = ? AND user_id = ?`, commentID, userID)
	} else {
		_, err = s.db.Exec(`UPDATE comment_reactions SET type = ? WHERE comment_id = ? AND user_id = ?`, reactionType, commentID, userID)
	}
	return err
}

func (s *service) GetAllCategories() ([]models.Category, error) {
	rows, err := s.db.Query("SELECT id, name FROM categories")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []models.Category
	for rows.Next() {
		var c models.Category
		if err := rows.Scan(&c.ID, &c.Name); err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}
	return categories, nil
}

func (s *service) DeletePost(id int) error {
	_, err := s.db.Exec(`DELETE FROM posts WHERE id = ?`, id)
	return err
}

func (s *service) DeleteComment(id int) error {
	_, err := s.db.Exec(`DELETE FROM comments WHERE id = ?`, id)
	return err
}
