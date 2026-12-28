package organizations

import "app/models"

func CanCreateApplication(role string) bool {
	return role == "owner" || role == "admin" || role == "developer"
}

func CanManageMembers(role string) bool {
	return role == "owner" || role == "admin"
}

func CanTransferOwnership(role string) bool { return role == "owner" }

func IsRole(role string) bool {
	switch role {
	case "owner", "admin", "developer", "viewer":
		return true
	default:
		return false
	}
}

func RoleFor(memberships []models.OrganizationMembership, organizationID int64) (string, bool) {
	for _, membership := range memberships {
		if membership.OrganizationID == organizationID {
			return membership.Role, true
		}
	}
	return "", false
}
