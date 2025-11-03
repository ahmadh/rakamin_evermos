package utils

import "github.com/gofiber/fiber/v2"

// AuthorizeOwner memeriksa apakah pengguna yang terautentikasi adalah pemilik sumber daya
func AuthorizeOwner(c *fiber.Ctx, ownerID uint) bool {
	userID := c.Locals("user_id").(uint)
	return userID == ownerID
}
