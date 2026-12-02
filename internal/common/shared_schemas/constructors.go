// common/constructobject.go
package sharedschemas

import (
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/shared/models"
)

const (
	// Values required to unset, not just empty values.
	EmptySiteName     = ""
	EmptySiteId       = -1
	EmptyCategoryName = ""
	EmptyCategoryId   = 0
)

// ConstructSharedResourceSite constructs a SharedResourceSite object from the provided schema data,
func ConstructSharedResourceSite(siteId int) *models.SharedResourceSite {
	if siteId == 0 || siteId == -1 {
		return &models.SharedResourceSite{
			ID:   EmptySiteId,
			Name: EmptySiteName,
		}
	}

	return &models.SharedResourceSite{ID: siteId}
}

// ConstructSharedResourceCategory constructs a SharedResourceCategory object from the provided schema data,
func ConstructSharedResourceCategory(categoryId int) *models.SharedResourceCategory {
	if categoryId == 0 || categoryId == -1 {
		return &models.SharedResourceCategory{
			ID:   EmptySiteId,
			Name: EmptySiteName,
		}
	}

	return &models.SharedResourceCategory{ID: categoryId}
}
