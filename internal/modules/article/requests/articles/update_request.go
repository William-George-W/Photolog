package articles

import "mime/multipart"

type UpdateRequest struct {
	Title    string                `form:"title" binding:"required,min=2,max=100"`
	Content  string                `form:"content" binding:"required,min=10"`
	Image    *multipart.FileHeader `form:"image"`
	Document *multipart.FileHeader `form:"document"`
}
