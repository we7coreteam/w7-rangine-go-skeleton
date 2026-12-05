package setting

import (
	"context"
	"errors"
	"fmt"

	"github.com/we7coreteam/w7-rangine-go-skeleton/common/accessor"
	"github.com/we7coreteam/w7-rangine-go-skeleton/common/dao"
	"github.com/we7coreteam/w7-rangine-go-skeleton/common/entity"
	"gorm.io/gorm"
)

// settingField selects the JSON member by name and checks the caller's type.
func settingField[T any](name string, value *accessor.SettingValueOption) (**T, error) {
	var field any
	switch name {
	case "basic":
		field = &value.Basic
	default:
		return nil, fmt.Errorf("unknown setting %q", name)
	}
	pointer, ok := field.(**T)
	if !ok {
		return nil, fmt.Errorf("setting %q: incompatible type %T", name, new(T))
	}
	return pointer, nil
}

// Get fills dest when the named setting exists. A missing value returns false, nil.
func Get[T any](ctx context.Context, name string, dest *T) (bool, error) {
	if dest == nil {
		return false, fmt.Errorf("setting %q: nil destination", name)
	}
	var value accessor.SettingValueOption
	field, err := settingField[T](name, &value)
	if err != nil {
		return false, err
	}
	setting := dao.Setting
	row, err := setting.WithContext(ctx).Where(setting.Name.Eq(name)).First()
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, nil
	}
	if err != nil || row.Value == nil {
		return false, err
	}
	value = *row.Value
	if *field == nil {
		return false, nil
	}
	*dest = **field
	return true, nil
}

// Save creates or replaces the named setting with its typed value.
func Save[T any](ctx context.Context, name string, data T) error {
	value := &accessor.SettingValueOption{}
	field, err := settingField[T](name, value)
	if err != nil {
		return err
	}
	*field = &data
	row := &entity.Setting{Name: name, Value: value}
	return dao.Setting.WithContext(ctx).UnderlyingDB().Transaction(func(tx *gorm.DB) error {
		setting := dao.Use(tx).Setting
		// Take the SQLite write lock before deciding whether to insert.
		result, err := setting.Where(setting.Name.Eq(name)).Select(setting.Value).Updates(row)
		if err != nil || result.RowsAffected > 0 {
			return err
		}
		return setting.Create(row)
	})
}
