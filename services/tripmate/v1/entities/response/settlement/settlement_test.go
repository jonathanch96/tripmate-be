package settlementresponse

import (
	"testing"

	"github.com/google/uuid"
	"github.com/jblabs/tripmate-be/pkg/tripctx"
	domainsettlement "github.com/jblabs/tripmate-be/services/tripmate/v1/entities/domain/settlement"
)

func TestFromDomainExposesCreator(t *testing.T) {
	creator := uuid.New()
	got := FromDomain(domainsettlement.Settlement{ID: uuid.New(), CreatedByUserID: creator, Currency: "PHP"}, tripctx.TripContext{})
	if got.CreatedByUserID != creator {
		t.Fatalf("CreatedByUserID = %s, want %s", got.CreatedByUserID, creator)
	}
}
