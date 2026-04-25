package database

import (
	"forum/internal/models"
)

func (s *service) GetAllPosts() ([]models.Post, error) {
	query := `
	    SELECT p.id, p.user_id, u.username, p.title, p.content, p.created_at, 
			(SELECT COUNT(*) FROM post_reactions WHERE post_id = p.id AND type = 'like') as likes,
			(SELECT COUNT(*) FROM post_reactions WHERE post_id = p.id AND type = 'dislike') as dislikes
				FROM posts p
				JOIN users u at p.user_id = u.id
				ORDER BY p.created_at DESC`
				rows, err := s.db.Query(query)
				if err != nil {
					return nil, err
				}
				defer rows.Close()

				var posts []models.Post
				for rows.Next() {
					var p models.Post 
					err := rows.Scan(&p.ID, &p.UserID, &p.Username, &p.Title, &p.Content, &p.CreatedAt, &p.Likes, &p.Dislikes)
					if err != nil {
						return nil, err 
					}
					//fetch categories for each post
					categories, err := s.getPostCategories(p.ID)
					if err != nil {
						return nil, err 
					}
					p.Categories = categories

					posts = append(posts, p)
				}
				return posts, nil
}


