package biopage

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	links "github.com/Linkxtr/laravel-links-go"
)

type rowScanner interface {
	Scan(dest ...any) error
}

var sqlTimeLayouts = []string{
	"2006-01-02 15:04:05.999999999Z07:00",
	"2006-01-02T15:04:05.999999999Z07:00",
	"2006-01-02 15:04:05.999999999",
	"2006-01-02T15:04:05.999999999",
	"2006-01-02 15:04:05",
	"2006-01-02",
}

func parseFlexibleTime(src any) (time.Time, bool, error) {
	if src == nil {
		return time.Time{}, false, nil
	}
	switch v := src.(type) {
	case time.Time:
		return v.UTC(), true, nil
	case string:
		if v == "" {
			return time.Time{}, false, nil
		}
		for _, layout := range sqlTimeLayouts {
			if t, err := time.ParseInLocation(layout, v, time.UTC); err == nil {
				return t.UTC(), true, nil
			}
		}
		return time.Time{}, false, fmt.Errorf("biopage: cannot parse timestamp %q", v)
	case []byte:
		return parseFlexibleTime(string(v))
	default:
		return time.Time{}, false, fmt.Errorf("biopage: unsupported timestamp type %T", src)
	}
}

func scanBioPageRow(row rowScanner) (*BioPage, error) {
	var p BioPage
	var tenantID, ownerType, ownerID, bio, avatarURL, seoTitle, seoDesc, themeJSON, qrJSON sql.NullString
	var campaignID, createdBy sql.NullInt64
	var status string
	var createdRaw, updatedRaw any

	err := row.Scan(
		&p.ID, &p.UUID, &tenantID, &ownerType, &ownerID, &campaignID,
		&p.Handle, &p.DisplayName, &bio, &avatarURL, &seoTitle, &seoDesc,
		&themeJSON, &qrJSON, &status, &p.ViewsCount, &createdBy, &createdRaw, &updatedRaw,
	)
	if err != nil {
		return nil, err
	}
	p.TenantID = nullStringPtr(tenantID)
	p.OwnerType = nullStringPtr(ownerType)
	p.OwnerID = nullStringPtr(ownerID)
	p.CampaignID = nullInt64Ptr(campaignID)
	p.Bio = nullStringPtr(bio)
	p.AvatarURL = nullStringPtr(avatarURL)
	p.SEOTitle = nullStringPtr(seoTitle)
	p.SEODescription = nullStringPtr(seoDesc)
	p.Status = BioPageStatus(status)
	p.CreatedBy = nullInt64Ptr(createdBy)

	if themeJSON.Valid && themeJSON.String != "" {
		var tc ThemeConfig
		if err := json.Unmarshal([]byte(themeJSON.String), &tc); err != nil {
			return nil, err
		}
		p.Theme = &tc
	}
	if qrJSON.Valid && qrJSON.String != "" {
		if err := json.Unmarshal([]byte(qrJSON.String), &p.QROptions); err != nil {
			return nil, err
		}
	}
	if t, ok, err := parseFlexibleTime(createdRaw); err != nil {
		return nil, err
	} else if ok {
		p.CreatedAt = t
	}
	if t, ok, err := parseFlexibleTime(updatedRaw); err != nil {
		return nil, err
	} else if ok {
		p.UpdatedAt = t
	}
	return &p, nil
}

func scanBioBlockRow(row rowScanner) (*BioBlock, error) {
	var b BioBlock
	var linkID sql.NullInt64
	var linkSlug, label, urlStr, payloadJSON sql.NullString
	var blockType string
	var startsRaw, endsRaw, createdRaw, updatedRaw any

	err := row.Scan(
		&b.ID, &b.UUID, &b.BioPageID, &linkID, &linkSlug,
		&blockType, &label, &urlStr, &payloadJSON, &b.SortOrder, &b.IsActive,
		&startsRaw, &endsRaw, &createdRaw, &updatedRaw,
	)
	if err != nil {
		return nil, err
	}
	b.LinkID = nullInt64Ptr(linkID)
	b.LinkSlug = nullStringPtr(linkSlug)
	b.Type = BlockType(blockType)
	b.Label = nullStringPtr(label)
	b.URL = nullStringPtr(urlStr)

	if payloadJSON.Valid && payloadJSON.String != "" {
		if err := json.Unmarshal([]byte(payloadJSON.String), &b.Payload); err != nil {
			return nil, err
		}
	}
	if t, ok, err := parseFlexibleTime(startsRaw); err != nil {
		return nil, err
	} else if ok {
		b.StartsAt = &t
	}
	if t, ok, err := parseFlexibleTime(endsRaw); err != nil {
		return nil, err
	} else if ok {
		b.EndsAt = &t
	}
	if t, ok, err := parseFlexibleTime(createdRaw); err != nil {
		return nil, err
	} else if ok {
		b.CreatedAt = t
	}
	if t, ok, err := parseFlexibleTime(updatedRaw); err != nil {
		return nil, err
	} else if ok {
		b.UpdatedAt = t
	}
	return &b, nil
}

func scanPixelRow(row rowScanner) (*links.LinkPixel, error) {
	var p links.LinkPixel
	var tenantID, ownerType, ownerID, customScript sql.NullString
	var provider string
	var createdRaw, updatedRaw any

	err := row.Scan(
		&p.ID, &p.UUID, &tenantID, &ownerType, &ownerID, &p.Name,
		&provider, &p.PixelID, &customScript, &p.IsActive, &createdRaw, &updatedRaw,
	)
	if err != nil {
		return nil, err
	}
	p.TenantID = nullStringPtr(tenantID)
	p.OwnerType = nullStringPtr(ownerType)
	p.OwnerID = nullStringPtr(ownerID)
	p.CustomScript = nullStringPtr(customScript)
	p.Provider = links.PixelProvider(provider)

	if t, ok, err := parseFlexibleTime(createdRaw); err != nil {
		return nil, err
	} else if ok {
		p.CreatedAt = t
	}
	if t, ok, err := parseFlexibleTime(updatedRaw); err != nil {
		return nil, err
	} else if ok {
		p.UpdatedAt = t
	}
	return &p, nil
}

func nullStringPtr(ns sql.NullString) *string {
	if !ns.Valid {
		return nil
	}
	s := ns.String
	return &s
}

func nullInt64Ptr(ni sql.NullInt64) *int64 {
	if !ni.Valid {
		return nil
	}
	v := ni.Int64
	return &v
}
