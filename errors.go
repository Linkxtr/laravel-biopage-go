package biopage

import (
	"errors"

	links "github.com/Linkxtr/laravel-links-go"
)

var (
	// ErrBioPageNotFound indicates that no matching published bio page exists.
	ErrBioPageNotFound = errors.New("biopage: bio page not found")

	// ErrBioPageArchived indicates that the requested bio page has been archived (HTTP 410).
	ErrBioPageArchived = errors.New("biopage: bio page is archived")

	// ErrBlockNotFound indicates that no matching bio block exists.
	ErrBlockNotFound = errors.New("biopage: bio block not found")

	// ErrDuplicateHandle indicates a unique constraint violation on handle.
	ErrDuplicateHandle = errors.New("biopage: duplicate bio page handle")

	// ErrInvalidHandle indicates an invalid or reserved bio page handle.
	ErrInvalidHandle = errors.New("biopage: invalid bio page handle")

	// ErrInvalidTheme indicates an invalid theme color, mode, or property.
	ErrInvalidTheme = errors.New("biopage: invalid bio page theme")

	// ErrInvalidBlock indicates an invalid block type, label, URL, payload, or schedule window.
	ErrInvalidBlock = errors.New("biopage: invalid bio block")

	// ErrInvalidBioPage indicates invalid bio page attributes such as display_name, avatar_url, or status.
	ErrInvalidBioPage = errors.New("biopage: invalid bio page attributes")

	// ErrUnsupportedDialect indicates an unrecognized SQL database dialect.
	ErrUnsupportedDialect = links.ErrUnsupportedDialect
)
