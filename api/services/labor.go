package services

import (
	"database/sql"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/Improwised/golang-api/models"
	"github.com/doug-martin/goqu/v9"
	"github.com/rs/xid"
)

// MaxAadhaarFileSize is the largest Aadhaar card file accepted
const MaxAadhaarFileSize = 5 << 20

const duplicateAadhaar = RuleError("this Aadhaar number is already used for another labor")

// Accepted card types and the extension each is stored with
var aadhaarFileTypes = map[string]string{
	"image/jpeg":      ".jpg",
	"image/png":       ".png",
	"application/pdf": ".pdf",
}

// LaborService handles labor profiles and their KYC
type LaborService struct {
	db        *goqu.Database
	uploadDir string
}

// NewLaborService returns a labor service that keeps Aadhaar cards in uploadDir
func NewLaborService(db *goqu.Database, uploadDir string) *LaborService {
	return &LaborService{db: db, uploadDir: filepath.Join(uploadDir, "aadhaar")}
}

// List returns every labor with balances
func (svc *LaborService) List() ([]models.Labor, error) {
	return models.NewLaborModel(svc.db).List()
}

// Get returns one labor with balances
func (svc *LaborService) Get(id string) (models.Labor, error) {
	return models.NewLaborModel(svc.db).GetByID(id)
}

// Create adds a labor
func (svc *LaborService) Create(in models.LaborInput) (models.Labor, error) {
	id, err := models.NewLaborModel(svc.db).Insert(in)
	if err != nil {
		return models.Labor{}, err
	}
	return svc.Get(id)
}

// Update changes a labor. A new daily rate only applies to work logged later.
func (svc *LaborService) Update(id string, in models.LaborInput) (models.Labor, error) {
	if err := models.NewLaborModel(svc.db).Update(id, in); err != nil {
		return models.Labor{}, err
	}
	return svc.Get(id)
}

// Delete removes a labor without history, together with the KYC
func (svc *LaborService) Delete(id string) error {
	var file string
	err := svc.db.WithTx(func(tx *goqu.TxDatabase) error {
		labors, kycs := models.NewLaborModel(tx), models.NewLaborKYCModel(tx)

		used, err := labors.HasHistory(id)
		if err != nil {
			return err
		}
		if used {
			return RuleError("this labor has work, advances or payouts, so the profile can't be deleted")
		}

		kyc, err := kycs.GetByLaborID(id)
		if err != nil && err != sql.ErrNoRows {
			return err
		}
		if kyc.AadhaarFilePath != nil {
			file = *kyc.AadhaarFilePath
		}
		if err := kycs.Delete(id); err != nil {
			return err
		}
		return labors.Delete(id)
	})
	if err != nil {
		return err
	}
	return svc.removeFile(file)
}

// ListKYC returns every labor with its KYC state
func (svc *LaborService) ListKYC() ([]models.LaborKYCStatus, error) {
	return models.NewLaborKYCModel(svc.db).List()
}

// GetKYC returns the KYC of a labor
func (svc *LaborService) GetKYC(laborID string) (models.LaborKYC, error) {
	return models.NewLaborKYCModel(svc.db).GetByLaborID(laborID)
}

// SaveKYC adds or changes the KYC of a labor. Without a file, the card that is
// already stored is kept.
func (svc *LaborService) SaveKYC(laborID, name, number string, file []byte) (models.LaborKYC, error) {
	number = strings.NewReplacer(" ", "", "-", "").Replace(number)
	if name == "" || len(name) > 100 {
		return models.LaborKYC{}, InputError("aadhaar_name is required, up to 100 characters")
	}
	if len(number) != 12 || strings.Trim(number, "0123456789") != "" {
		return models.LaborKYC{}, InputError("aadhaar_number must be 12 digits")
	}

	newFile, err := svc.storeFile(file)
	if err != nil {
		return models.LaborKYC{}, err
	}

	var oldFile string
	err = svc.db.WithTx(func(tx *goqu.TxDatabase) error {
		if _, err := models.NewLaborModel(tx).GetByID(laborID); err != nil {
			return err
		}

		kycs := models.NewLaborKYCModel(tx)
		old, err := kycs.GetByLaborID(laborID)
		if err == sql.ErrNoRows {
			return kycs.Insert(laborID, name, number, newFile)
		}
		if err != nil {
			return err
		}

		path := newFile
		if old.AadhaarFilePath != nil {
			if newFile == "" {
				path = *old.AadhaarFilePath
			} else {
				oldFile = *old.AadhaarFilePath
			}
		}
		return kycs.Update(laborID, name, number, path)
	})
	if err != nil {
		// The new card belongs to nothing now
		if rmErr := svc.removeFile(newFile); rmErr != nil {
			return models.LaborKYC{}, rmErr
		}
		if models.IsUniqueViolation(err) {
			err = duplicateAadhaar
		}
		return models.LaborKYC{}, err
	}

	if err := svc.removeFile(oldFile); err != nil {
		return models.LaborKYC{}, err
	}
	return svc.GetKYC(laborID)
}

// ReadKYCFile returns the stored Aadhaar card and its content type
func (svc *LaborService) ReadKYCFile(laborID string) ([]byte, string, error) {
	kyc, err := svc.GetKYC(laborID)
	if err != nil {
		return nil, "", err
	}
	if kyc.AadhaarFilePath == nil {
		return nil, "", sql.ErrNoRows
	}
	content, err := os.ReadFile(filepath.Join(svc.uploadDir, filepath.Base(*kyc.AadhaarFilePath)))
	if err != nil {
		return nil, "", err
	}
	return content, http.DetectContentType(content), nil
}

// storeFile saves a card under a name we choose, never the uploaded file name
func (svc *LaborService) storeFile(content []byte) (string, error) {
	if len(content) == 0 {
		return "", nil
	}
	if len(content) > MaxAadhaarFileSize {
		return "", InputError("the Aadhaar card file can't be larger than 5 MB")
	}
	ext, ok := aadhaarFileTypes[http.DetectContentType(content)]
	if !ok {
		return "", InputError("the Aadhaar card must be a JPG, PNG or PDF file")
	}
	if err := os.MkdirAll(svc.uploadDir, 0o700); err != nil {
		return "", err
	}
	name := xid.New().String() + ext
	return name, os.WriteFile(filepath.Join(svc.uploadDir, name), content, 0o600)
}

func (svc *LaborService) removeFile(name string) error {
	if name == "" {
		return nil
	}
	err := os.Remove(filepath.Join(svc.uploadDir, filepath.Base(name)))
	if os.IsNotExist(err) {
		return nil
	}
	return err
}
