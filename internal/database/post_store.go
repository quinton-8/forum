package database

import (
	"database/sql"
	"fmt"
	"forum/internal/models"
)

func (s *service) CreatePost(userID string, title, content, imagePath string, categoryIDs []int) (int, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	query := `INSERT INTO posts (user_id, title, content, image_path) VALUES (?, ?, ?, ?)`
	result, err := tx.Exec(query, userID, title, content, imagePath)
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
		p.id, p.user_id, u.username, u.avatar, p.title, p.content, p.image_path, p.created_at,
		(SELECT COUNT(*) FROM post_reactions WHERE post_id = p.id AND type = 'like') as likes,
		(SELECT COUNT(*) FROM post_reactions WHERE post_id = p.id AND type = 'dislike') as dislikes
	FROM posts p
	JOIN users u ON p.user_id = u.id
	ORDER BY p.created_at DESC`

	rows, err := s.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("GetAllPosts Query failed: %w", err)
	}
	defer rows.Close()

	posts, err := s.scanPosts(rows)
	if err != nil {
		return nil, fmt.Errorf("GetAllPosts scanPosts failed: %w", err)
	}
	return posts, nil
}

func (s *service) GetPostByID(id int) (*models.Post, error) {
	query := `
	SELECT 
		p.id, p.user_id, u.username, u.avatar, p.title, p.content, p.image_path, p.created_at,
		(SELECT COUNT(*) FROM post_reactions WHERE post_id = p.id AND type = 'like') as likes,
		(SELECT COUNT(*) FROM post_reactions WHERE post_id = p.id AND type = 'dislike') as dislikes
	FROM posts p
	JOIN users u ON p.user_id = u.id
	WHERE p.id = ?`

	var p models.Post
	var avatar, imagePath sql.NullString
	err := s.db.QueryRow(query, id).Scan(&p.ID, &p.UserID, &p.Username, &avatar, &p.Title, &p.Content, &imagePath, &p.CreatedAt, &p.Likes, &p.Dislikes)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	p.AuthorAvatar = avatar.String
	p.ImagePath = imagePath.String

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
		p.id, p.user_id, u.username, u.avatar, p.title, p.content, p.image_path, p.created_at,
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
		p.id, p.user_id, u.username, u.avatar, p.title, p.content, p.image_path, p.created_at,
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
		p.id, p.user_id, u.username, u.avatar, p.title, p.content, p.image_path, p.created_at,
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
		var avatar, imagePath sql.NullString
		err := rows.Scan(&p.ID, &p.UserID, &p.Username, &avatar, &p.Title, &p.Content, &imagePath, &p.CreatedAt, &p.Likes, &p.Dislikes)
		if err != nil {
			return nil, err
		}
		p.AuthorAvatar = avatar.String
		p.ImagePath = imagePath.String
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
		c.id, c.post_id, c.user_id, u.username, u.avatar, c.content, c.created_at,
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
		var avatar sql.NullString
		err := rows.Scan(&cm.ID, &cm.PostID, &cm.UserID, &cm.Username, &avatar, &cm.Content, &cm.CreatedAt, &cm.Likes, &cm.Dislikes)
		if err != nil {
			return nil, err
		}
		cm.AuthorAvatar = avatar.String
		comments = append(comments, cm)
	}
	return comments, nil
}

func (s *service) GetCommentByID(id int) (*models.Comment, error) {
	query := `
	SELECT 
		c.id, c.post_id, c.user_id, u.username, u.avatar, c.content, c.created_at,
		(SELECT COUNT(*) FROM comment_reactions WHERE comment_id = c.id AND type = 'like') as likes,
		(SELECT COUNT(*) FROM comment_reactions WHERE comment_id = c.id AND type = 'dislike') as dislikes
	FROM comments c
	JOIN users u ON c.user_id = u.id
	WHERE c.id = ?`

	var cm models.Comment
	var avatar sql.NullString
	err := s.db.QueryRow(query, id).Scan(&cm.ID, &cm.PostID, &cm.UserID, &cm.Username, &avatar, &cm.Content, &cm.CreatedAt, &cm.Likes, &cm.Dislikes)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	cm.AuthorAvatar = avatar.String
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

func (s *service) UpdatePost(id int, title, content, imagePath string, categoryIDs []int) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}

	_, err = tx.Exec(`UPDATE posts SET title = ?, content = ?, image_path = ? WHERE id = ?`, title, content, imagePath, id)
	if err != nil {
		tx.Rollback()
		return err
	}

	_, err = tx.Exec(`DELETE FROM post_categories WHERE post_id = ?`, id)
	if err != nil {
		tx.Rollback()
		return err
	}

	for _, catID := range categoryIDs {
		_, err = tx.Exec(`INSERT INTO post_categories (post_id, category_id) VALUES (?, ?)`, id, catID)
		if err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit()
}

func (s *service) DeletePost(id int) error {
	_, err := s.db.Exec(`DELETE FROM posts WHERE id = ?`, id)
	return err
}

func (s *service) UpdateComment(id int, content string) error {
	_, err := s.db.Exec(`UPDATE comments SET content = ? WHERE id = ?`, content, id)
	return err
}

func (s *service) DeleteComment(id int) error {
	_, err := s.db.Exec(`DELETE FROM comments WHERE id = ?`, id)
	return err
}

func (s *service) CreateModeratorRequest(userID string) error {
	_, err := s.db.Exec(`INSERT INTO moderator_requests (user_id) VALUES (?)`, userID)
	return err
}

func (s *service) GetPendingModeratorRequests() ([]models.ModeratorRequest, error) {
	rows, err := s.db.Query(`
		SELECT r.id, r.user_id, u.username, r.status, r.created_at 
		FROM moderator_requests r
		JOIN users u ON r.user_id = u.id
		WHERE r.status = 'pending'
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var requests []models.ModeratorRequest
	for rows.Next() {
		var r models.ModeratorRequest
		if err := rows.Scan(&r.ID, &r.UserID, &r.Username, &r.Status, &r.CreatedAt); err != nil {
			return nil, err
		}
		requests = append(requests, r)
	}
	return requests, nil
}

func (s *service) UpdateModeratorRequestStatus(requestID int, status string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}

	_, err = tx.Exec(`UPDATE moderator_requests SET status = ? WHERE id = ?`, status, requestID)
	if err != nil {
		tx.Rollback()
		return err
	}

	if status == "approved" {
		var userID string
		err = tx.QueryRow(`SELECT user_id FROM moderator_requests WHERE id = ?`, requestID).Scan(&userID)
		if err != nil {
			tx.Rollback()
			return err
		}
		_, err = tx.Exec(`UPDATE users SET role = 'moderator' WHERE id = ?`, userID)
		if err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit()
}

func (s *service) CreateReport(reporterID string, postID, commentID *int, reason string) error {
	_, err := s.db.Exec(`
		INSERT INTO reports (reporter_id, post_id, comment_id, reason) 
		VALUES (?, ?, ?, ?)`, reporterID, postID, commentID, reason)
	return err
}

func (s *service) GetPendingReports() ([]models.Report, error) {
	rows, err := s.db.Query(`
		SELECT r.id, r.reporter_id, u.username, r.post_id, r.comment_id, r.reason, r.status, r.created_at 
		FROM reports r
		JOIN users u ON r.reporter_id = u.id
		WHERE r.status = 'pending'
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reports []models.Report
	for rows.Next() {
		var r models.Report
		if err := rows.Scan(&r.ID, &r.ReporterID, &r.Reporter, &r.PostID, &r.CommentID, &r.Reason, &r.Status, &r.CreatedAt); err != nil {
			return nil, err
		}
		reports = append(reports, r)
	}
	return reports, nil
}

func (s *service) UpdateReportStatus(reportID int, status string) error {
	_, err := s.db.Exec(`UPDATE reports SET status = ? WHERE id = ?`, status, reportID)
	return err
}
