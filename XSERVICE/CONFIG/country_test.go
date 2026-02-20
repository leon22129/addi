package CONFIG_test

import (
	"errors"
	"regexp"
	"strings"
	"testing"

	"Translator/XSERVICE/CONFIG"

	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
)

// MockDB simulates database interactions for both create and update.
type MockDB struct {
	GetCountryByIDFunc   func(id string) (*CONFIG.Country, error)
	GetCountryByCodeFunc func(code string) (*CONFIG.Country, error)
	CreateCountryFunc    func(c *CONFIG.Country) error
	SaveCountryFunc      func(c *CONFIG.Country) error
}

func (m *MockDB) GetByID(id string) (*CONFIG.Country, error) {
	if m.GetCountryByIDFunc != nil {
		return m.GetCountryByIDFunc(id)
	}
	return nil, errors.New("GetCountryByIDFunc not implemented")
}
func (m *MockDB) GetByCode(code string) (*CONFIG.Country, error) {
	if m.GetCountryByCodeFunc != nil {
		return m.GetCountryByCodeFunc(code)
	}
	return nil, errors.New("GetCountryByCodeFunc not implemented")
}
func (m *MockDB) CreateCountry(c *CONFIG.Country) error {
	if m.CreateCountryFunc != nil {
		return m.CreateCountryFunc(c)
	}
	return errors.New("CreateCountryFunc not implemented")
}
func (m *MockDB) SaveCountry(c *CONFIG.Country) error {
	if m.SaveCountryFunc != nil {
		return m.SaveCountryFunc(c)
	}
	return errors.New("SaveCountryFunc not implemented")
}

// The actual business-logic functions under test.
// You can define them in your CONFIG package if you prefer, but here is a stub:

func CreateCountryMocked(db *MockDB, c *CONFIG.Country) error {
	// Trim name
	c.CountryName = strings.TrimSpace(c.CountryName)
	if c.CountryName == "" {
		return errors.New("country_name: cannot be empty")
	}
	if len(c.CountryName) > 100 {
		return errors.New("country_name: cannot exceed 100 characters")
	}

	c.ID = strings.TrimSpace(c.ID)
	matched, _ := regexp.MatchString(`^[A-Z]{2}$`, c.ID)
	if !matched {
		return errors.New("country_code: must be exactly 2 uppercase letters")
	}

	// Check duplicates
	existing, err := db.GetByCode(c.ID)
	if err == nil && existing != nil && existing.ID != "" {
		return errors.New("duplicate country_code")
	} else if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	// Attempt create
	if err := db.CreateCountry(c); err != nil {
		return err
	}
	return nil
}

func UpdateCountryMocked(db *MockDB, id, newName, newCode string) (*CONFIG.Country, error) {
	// Check if record exists
	existing, err := db.GetByID(id)
	if err != nil {
		return nil, errors.New("not found")
	}

	// Validate name
	newName = strings.TrimSpace(newName)
	if newName == "" {
		return nil, errors.New("country_name: cannot be empty")
	}
	if len(newName) > 100 {
		return nil, errors.New("country_name: cannot exceed 100 characters")
	}

	// Validate code
	newCode = strings.TrimSpace(newCode)
	matched, _ := regexp.MatchString(`^[A-Z]{2}$`, newCode)
	if !matched {
		return nil, errors.New("country_code: must be 2 uppercase letters")
	}

	// Check duplicates if changed
	if newCode != existing.ID {
		dup, err := db.GetByCode(newCode)
		if err == nil && dup != nil && dup.ID != id {
			return nil, errors.New("duplicate country_code")
		} else if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
	}

	// Applying the existing update changes
	existing.CountryName = newName
	existing.ID = newCode

	// Attempt save
	if err := db.SaveCountry(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

// unit tests for CreateCountry..
func TestCreateCountry(t *testing.T) {
	tests := []struct {
		name    string
		country CONFIG.Country
		mockDB  *MockDB
		wantErr string
	}{
		{
			name: "Success create",
			country: CONFIG.Country{
				CountryName: "France",
				ID:          "FR",
			},
			mockDB: &MockDB{
				GetCountryByCodeFunc: func(code string) (*CONFIG.Country, error) {
					return nil, gorm.ErrRecordNotFound
				},
				CreateCountryFunc: func(c *CONFIG.Country) error {
					c.ID = "generated-id-1234"
					return nil
				},
			},
		},
		{
			name: "Empty name",
			country: CONFIG.Country{
				CountryName: "",
				ID:          "FR",
			},
			mockDB:  &MockDB{},
			wantErr: "country_name: cannot be empty",
		},
		{
			name: "Name too long",
			country: CONFIG.Country{
				CountryName: strings.Repeat("A", 101),
				ID:          "FR",
			},
			mockDB:  &MockDB{},
			wantErr: "country_name: cannot exceed 100 characters",
		},
		{
			name: "Invalid code format",
			country: CONFIG.Country{
				CountryName: "France",
				ID:          "FRA",
			},
			mockDB:  &MockDB{},
			wantErr: "country_code: must be exactly 2 uppercase letters",
		},
		{
			name: "Duplicate code",
			country: CONFIG.Country{
				CountryName: "England",
				ID:          "EN",
			},
			mockDB: &MockDB{
				GetCountryByCodeFunc: func(code string) (*CONFIG.Country, error) {
					return &CONFIG.Country{ID: "some-existing-id"}, nil
				},
			},
			wantErr: "duplicate country_code",
		},
		{
			name: "DB create error",
			country: CONFIG.Country{
				CountryName: "USA",
				ID:          "US",
			},
			mockDB: &MockDB{
				GetCountryByCodeFunc: func(code string) (*CONFIG.Country, error) {
					return nil, gorm.ErrRecordNotFound
				},
				CreateCountryFunc: func(c *CONFIG.Country) error {
					return errors.New("db error")
				},
			},
			wantErr: "db error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := CreateCountryMocked(tt.mockDB, &tt.country)
			if tt.wantErr == "" {
				assert.NoError(t, err)
			} else {
				assert.EqualError(t, err, tt.wantErr)
			}
		})
	}
}

// unit tests for UpdateCountry

func TestUpdateCountry(t *testing.T) {
	tests := []struct {
		name            string
		id              string
		newName         string
		newCode         string
		mockDB          *MockDB
		wantErr         string
		mockExistingRec CONFIG.Country
	}{
		{
			name:    "Success update name",
			id:      "existing-id",
			newName: "NewFrance",
			newCode: "FR",
			mockExistingRec: CONFIG.Country{
				CountryName: "France",
				ID:          "FR",
			},
			mockDB: &MockDB{
				GetCountryByIDFunc: func(id string) (*CONFIG.Country, error) {
					return &CONFIG.Country{
						CountryName: "France",
						ID:          "FR",
					}, nil
				},
				SaveCountryFunc: func(c *CONFIG.Country) error {
					return nil
				},
			},
		},
		{
			name:    "Not found record",
			id:      "missing-id",
			newName: "France",
			newCode: "FR",
			mockDB: &MockDB{
				GetCountryByIDFunc: func(id string) (*CONFIG.Country, error) {
					return nil, errors.New("some error")
				},
			},
			wantErr: "not found",
		},
		{
			name:    "Name empty",
			id:      "existing-id",
			newName: "",
			newCode: "FR",
			mockDB: &MockDB{
				GetCountryByIDFunc: func(id string) (*CONFIG.Country, error) {
					return &CONFIG.Country{
						CountryName: "France",
						ID:          "FR",
					}, nil
				},
			},
			wantErr: "country_name: cannot be empty",
		},
		{
			name:    "Invalid code format",
			id:      "existing-id",
			newName: "France",
			newCode: "XYZ",
			mockDB: &MockDB{
				GetCountryByIDFunc: func(id string) (*CONFIG.Country, error) {
					return &CONFIG.Country{
						CountryName: "France",
						ID:          "FR",
					}, nil
				},
			},
			wantErr: "country_code: must be 2 uppercase letters",
		},
		{
			name:    "Duplicate code",
			id:      "existing-id",
			newName: "France",
			newCode: "DE",
			mockDB: &MockDB{
				GetCountryByIDFunc: func(id string) (*CONFIG.Country, error) {
					return &CONFIG.Country{
						CountryName: "France",
						ID:          "FR",
					}, nil
				},
				GetCountryByCodeFunc: func(code string) (*CONFIG.Country, error) {
					return &CONFIG.Country{ID: "another-id"}, nil
				},
			},
			wantErr: "duplicate country_code",
		},
		{
			name:    "DB save error",
			id:      "existing-id",
			newName: "NewFrance",
			newCode: "FR",
			mockDB: &MockDB{
				GetCountryByIDFunc: func(id string) (*CONFIG.Country, error) {
					return &CONFIG.Country{CountryName: "France", ID: "FR"}, nil
				},
				SaveCountryFunc: func(c *CONFIG.Country) error {
					return errors.New("save error")
				},
			},
			wantErr: "save error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotRec, err := UpdateCountryMocked(tt.mockDB, tt.id, tt.newName, tt.newCode)
			if tt.wantErr == "" {
				assert.NoError(t, err, "expected no error")
				assert.NotNil(t, gotRec, "expected updated record")
				if gotRec != nil {
					assert.Equal(t, tt.newName, gotRec.CountryName)
					assert.Equal(t, tt.newCode, gotRec.ID)
				}
			} else {
				assert.EqualError(t, err, tt.wantErr)
				assert.Nil(t, gotRec)
			}
		})
	}
}
