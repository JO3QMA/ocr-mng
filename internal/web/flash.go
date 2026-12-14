package web

// flashBannerKind maps flash query keys to DADS notification banner types.
func flashBannerKind(flashKey string) (bannerType, titleKey string) {
	switch flashKey {
	case "delete_failed", "queue_failed", "invalid_pr", "invalid_model", "manual_add_api_failed":
		return "error", "flash.banner.error"
	case "manual_add_in_api", "repo_deleted_cleanup_warn":
		return "warning", "flash.banner.warning"
	default:
		return "success", "flash.banner.success"
	}
}

func applyFlashBanner(p *page, flashKey string) {
	if p.Flash == "" {
		return
	}
	p.FlashType, p.FlashTitleKey = flashBannerKind(flashKey)
	p.FlashTitle = p.L.T(p.FlashTitleKey)
	p.FlashBody = p.Flash
}