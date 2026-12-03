package sharedschemas

import (
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/shared/models"
)

// ConstructSharedResourceSiteV2 is ConstructSharedResourceSite for go-sdk-jamfpro-v2 types.
func ConstructSharedResourceSiteV2(siteId int) *models.SharedResourceSite {
	if siteId == 0 || siteId == -1 {
		return &models.SharedResourceSite{
			ID:   EmptySiteId,
			Name: EmptySiteName,
		}
	}

	return &models.SharedResourceSite{ID: siteId}
}

// ConstructSharedResourceCategoryV2 is ConstructSharedResourceCategory for go-sdk-jamfpro-v2 types.
func ConstructSharedResourceCategoryV2(categoryId int) *models.SharedResourceCategory {
	if categoryId == 0 || categoryId == -1 {
		return &models.SharedResourceCategory{
			ID:   EmptySiteId,
			Name: EmptySiteName,
		}
	}

	return &models.SharedResourceCategory{ID: categoryId}
}
