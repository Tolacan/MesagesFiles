package entities

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"

	domainerrors "github.com/lab-api/lab-api/internal/domain/errors"
)

func TestResult_CanBeVerifiedBy(t *testing.T) {
	uploaderID := uuid.New()
	otherChemistID := uuid.New()

	t.Run("cannot verify own result", func(t *testing.T) {
		result := &Result{
			ID:         uuid.New(),
			UploadedBy: uploaderID,
			Status:     ResultStatusDraft,
		}
		err := result.CanBeVerifiedBy(uploaderID)
		assert.ErrorIs(t, err, domainerrors.ErrCannotVerifyOwnResult)
	})

	t.Run("cannot verify non-draft result", func(t *testing.T) {
		result := &Result{
			ID:         uuid.New(),
			UploadedBy: uploaderID,
			Status:     ResultStatusVerified,
		}
		err := result.CanBeVerifiedBy(otherChemistID)
		assert.ErrorIs(t, err, domainerrors.ErrResultNotInDraft)
	})

	t.Run("can verify draft result by different chemist", func(t *testing.T) {
		result := &Result{
			ID:         uuid.New(),
			UploadedBy: uploaderID,
			Status:     ResultStatusDraft,
		}
		err := result.CanBeVerifiedBy(otherChemistID)
		assert.NoError(t, err)
	})
}
