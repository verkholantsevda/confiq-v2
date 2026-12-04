package configtypes_test

import (
	"errors"
	"testing"

	"confiq/internal/configtypes"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestConfigTypeInUseCannotBeDeleted(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&configtypes.ConfigType{}); err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("CREATE TABLE configs (id integer primary key autoincrement, config_type_id integer)").Error; err != nil {
		t.Fatal(err)
	}

	configType := &configtypes.ConfigType{Name: "WireGuard", ConfigTemplate: "template"}
	if err := db.Create(configType).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("INSERT INTO configs (config_type_id) VALUES (?)", configType.ID).Error; err != nil {
		t.Fatal(err)
	}

	service := configtypes.NewService(configtypes.NewRepository(db), nil)

	if err := service.Delete(1, configType.ID); !errors.Is(err, configtypes.ErrConfigTypeInUse) {
		t.Fatalf("Delete() error = %v, want config type in use", err)
	}

	var count int64
	if err := db.Model(&configtypes.ConfigType{}).Where("id = ?", configType.ID).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("config type was deleted despite being used by configurations")
	}
}
