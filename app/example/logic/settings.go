package logic

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/we7coreteam/w7-rangine-go-skeleton/common/accessor"
	"github.com/we7coreteam/w7-rangine-go-skeleton/common/service/setting"
)

var ErrInvalidTitle = errors.New("title must contain 1 to 80 characters")

func BasicSettings(ctx context.Context) (accessor.Basic, bool, error) {
	var basic accessor.Basic
	found, err := setting.Get(ctx, "basic", &basic)
	return basic, found, err
}

func SaveBasicSettings(ctx context.Context, basic accessor.Basic) (accessor.Basic, error) {
	basic.Title = strings.TrimSpace(basic.Title)
	if basic.Title == "" || utf8.RuneCountInString(basic.Title) > 80 {
		return basic, ErrInvalidTitle
	}
	return basic, setting.Save(ctx, "basic", basic)
}
