package profile

import "mime/multipart"

type UpdateRequest struct {
	Name                 string                `form:"name" binding:"required,min=3,max=100"`
	Email                string                `form:"email" binding:"required,email,min=3,max=100"`
	Introduction         string                `form:"introduction" binding:"max=1000"`
	Avatar               *multipart.FileHeader `form:"avatar"`
	OldPassword          string                `form:"old_password"`
	Password             string                `form:"password"`
	PasswordConfirmation string                `form:"password_confirmation"`
}
