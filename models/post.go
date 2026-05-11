package models

import "gorm.io/gorm"

type Post struct {
	gorm.Model
	Title    string    `gorm:"not null" json:"title" binding:"required"`
	Content  string    `gorm:"not null" json:"content" binding:"required"`
	UserID   uint      `json:"user_id"`
	User     User      `json:"user,omitempty"`
	Comments []Comment `json:"comments,omitempty"`
}

type PostResponse struct {
	ID        uint              `json:"id"`
	Title     string            `json:"title"`
	Content   string            `json:"content"`
	UserID    uint              `json:"user_id"`
	User      UserResponse      `json:"user,omitempty"`
	Comments  []CommentResponse `json:"comments,omitempty"`
	CreatedAt string            `json:"created_at"`
	UpdatedAt string            `json:"updated_at"`
}

func (p *Post) ToResponse() PostResponse {
	response := PostResponse{
		ID:        p.ID,
		Title:     p.Title,
		Content:   p.Content,
		UserID:    p.UserID,
		CreatedAt: p.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt: p.UpdatedAt.Format("2006-01-02 15:04:05"),
	}

	if p.User.ID != 0 {
		response.User = p.User.ToResponse()
	}

	if len(p.Comments) > 0 {
		comments := make([]CommentResponse, len(p.Comments))
		for i, comment := range p.Comments {
			comments[i] = comment.ToResponse()
		}
		response.Comments = comments
	}

	return response
}
