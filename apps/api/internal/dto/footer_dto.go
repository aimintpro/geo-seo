package dto

import "encoding/json"

type FooterConfigDTO struct {
	ID           uint              `json:"id"`
	BrandName    string            `json:"brand_name"`
	BrandLogo    string            `json:"brand_logo"`
	BrandDesc    string            `json:"brand_desc"`
	Copyright    string            `json:"copyright"`
	IcpNumber    string            `json:"icp_number"`
	PoliceNumber string            `json:"police_number"`
	SocialLinks  []SocialLink      `json:"social_links"`
	Columns      []FooterColumnDTO `json:"columns"`
}

type SocialLink struct {
	Name string `json:"name"`
	URL  string `json:"url"`
	Icon string `json:"icon,omitempty"`
}

type FooterColumnDTO struct {
	ID       uint            `json:"id"`
	Title    string          `json:"title"`
	Order    int             `json:"order"`
	FooterID uint            `json:"footer_id"`
	Links    []FooterLinkDTO `json:"links"`
}

type FooterLinkDTO struct {
	Title string `json:"title"`
	URL   string `json:"url"`
	Icon  string `json:"icon,omitempty"`
}

type UpdateFooterRequest struct {
	BrandName    string `json:"brand_name"`
	BrandLogo    string `json:"brand_logo"`
	BrandDesc    string `json:"brand_desc"`
	Copyright    string `json:"copyright"`
	IcpNumber    string `json:"icp_number"`
	PoliceNumber string `json:"police_number"`
	SocialLinks  string `json:"social_links"`
}

type CreateFooterColumnRequest struct {
	Title    string           `json:"title" binding:"required"`
	Order    int              `json:"order"`
	FooterID uint             `json:"footer_id"`
	Links    []FooterLinkDTO  `json:"links"`
}

type UpdateFooterColumnRequest struct {
	Title string          `json:"title"`
	Order int             `json:"order"`
	Links []FooterLinkDTO `json:"links"`
}

func ParseSocialLinks(jsonStr string) []SocialLink {
	if jsonStr == "" {
		return []SocialLink{}
	}
	var links []SocialLink
	json.Unmarshal([]byte(jsonStr), &links)
	return links
}

func ParseFooterLinks(jsonStr string) []FooterLinkDTO {
	if jsonStr == "" {
		return []FooterLinkDTO{}
	}
	var links []FooterLinkDTO
	json.Unmarshal([]byte(jsonStr), &links)
	return links
}
