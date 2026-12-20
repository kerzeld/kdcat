package main

import "fmt"

// buildComputedView mirrors the previous TypeScript computed view. Keep the
// expressions in the same order and with the same mix weights; the generated
// files are compared byte-for-byte against it.
func buildComputedView(view themeView) map[string]string {
	c := view.Colors
	accent := c["accent"].Color
	text := c["text"].Color
	surface0 := c["surface0"].Color
	surface1 := c["surface1"].Color
	surface2 := c["surface2"].Color
	overlay0 := c["overlay0"].Color
	overlay1 := c["overlay1"].Color
	overlay2 := c["overlay2"].Color
	subtext0 := c["subtext0"].Color
	mantle := c["mantle"].Color
	crust := c["crust"].Color
	base := c["base"].Color
	teal := c["teal"].Color
	green := c["green"].Color
	red := c["red"].Color
	yellow := c["yellow"].Color
	peach := c["peach"].Color
	sapphire := c["sapphire"].Color
	blue := c["blue"].Color
	lavender := c["lavender"].Color
	mauve := c["mauve"].Color

	rainbow := []Color{
		Mix(red, text, 0.8),
		Mix(peach, text, 0.8),
		Mix(yellow, text, 0.8),
		Mix(green, text, 0.8),
		Mix(sapphire, text, 0.8),
		Mix(lavender, text, 0.8),
		Mix(mauve, text, 0.8),
	}

	result := make(map[string]string, 128)
	for i, color := range rainbow {
		result[fmt.Sprintf("rainbow_%d", i)] = color.Hex()
		result[fmt.Sprintf("rainbow_opacity_%d", i)] = color.WithAlpha(0.4).Hexa()
	}

	result["border_variant"] = Mix(accent, surface0, 0.8).Hex()
	result["element_active"] = surface2.WithAlpha(0.3).Hexa()
	result["element_selected"] = surface0.WithAlpha(0.3).Hexa()
	result["drop_target_background"] = surface0.WithAlpha(0.4).Hexa()
	result["ghost_element_hover"] = surface1.WithAlpha(0.3).Hexa()
	result["ghost_element_active"] = surface2.WithAlpha(0.6).Hexa()
	result["ghost_element_selected"] = surface2.WithLightness(surface2.Lightness() + 10).WithAlpha(0.4).Hexa()
	result["search_match_background"] = teal.WithAlpha(0.2).Hexa()
	result["panel_indent_guide"] = surface0.WithAlpha(0.6).Hexa()
	result["scrollbar_thumb_background"] = surface2.WithAlpha(0.5).Hexa()
	result["scrollbar_track_border"] = text.WithAlpha(0.07).Hexa()
	result["minimap_thumb_background"] = accent.WithAlpha(0.2).Hexa()
	result["minimap_thumb_hover_background"] = accent.WithAlpha(0.4).Hexa()
	result["minimap_thumb_active_background"] = accent.WithAlpha(0.6).Hexa()
	result["editor_active_line_background"] = text.WithAlpha(0.07).Hexa()
	result["editor_invisible"] = overlay2.WithAlpha(0.4).Hexa()
	result["editor_document_highlight_bracket_background"] = accent.WithAlpha(0.09).Hexa()
	result["editor_document_highlight_read_background"] = subtext0.WithAlpha(0.16).Hexa()
	result["editor_document_highlight_write_background"] = subtext0.WithAlpha(0.16).Hexa()
	result["editor_indent_guide"] = surface0.WithAlpha(0.6).Hexa()
	result["background_elevated"] = mantle.WithLightness(mantle.Lightness() + 7).Hex()
	result["conflict_background"] = peach.WithAlpha(0.15).Hexa()
	result["created_background"] = green.WithAlpha(0.15).Hexa()
	result["deleted_background"] = red.WithAlpha(0.15).Hexa()
	result["ignored_background"] = overlay0.WithAlpha(0.15).Hexa()
	result["modified_background"] = yellow.WithAlpha(0.15).Hexa()
	result["renamed_background"] = sapphire.WithAlpha(0.15).Hexa()
	result["info_background"] = overlay2.WithAlpha(0.2).Hexa()
	result["warning_background"] = yellow.WithAlpha(0.12).Hexa()
	result["error_background"] = red.WithAlpha(0.12).Hexa()
	result["success_background"] = green.WithAlpha(0.12).Hexa()
	result["unreachable_background"] = red.WithAlpha(0.12).Hexa()
	result["player0_selection"] = overlay2.WithAlpha(0.25).Hexa()
	for i, color := range rainbow {
		result[fmt.Sprintf("player%d_selection", i+1)] = color.WithAlpha(0.25).Hexa()
	}
	result["version_control_conflict_marker_ours"] = green.WithAlpha(0.2).Hexa()
	result["version_control_conflict_marker_theirs"] = blue.WithAlpha(0.2).Hexa()
	result["editor_debugger_active_line_background"] = peach.WithAlpha(0.07).Hexa()
	result["tab_inactive_background"] = crust.WithLightness(crust.Lightness() - 3).Hex()

	result["glassy_border"] = Mix(surface0, accent, 0.8).Hex()
	result["glassy_surface_background"] = mantle.WithAlpha(0.9).Hexa()
	result["glassy_background"] = crust.WithAlpha(0.9).Hexa()
	result["glassy_status_bar_background"] = crust.WithAlpha(0.9).Hexa()
	result["glassy_title_bar_background"] = crust.WithAlpha(0.9).Hexa()
	result["glassy_title_bar_inactive_background"] = crust.WithAlpha(0.9).Hexa()
	result["glassy_toolbar_background"] = Mix(crust, accent, 0.8).WithAlpha(0.4).Hexa()
	result["glassy_tab_active_background"] = Mix(crust, accent, 0.8).WithAlpha(0.4).Hexa()
	result["glassy_search_match_background"] = surface2.WithLightness(surface2.Lightness() - 16).WithAlpha(0.8).Hexa()
	result["glassy_panel_overlay_background"] = base.WithLightness(base.Lightness() + 4).Hex()
	result["glassy_editor_document_highlight_bracket_background"] = accent.WithLightness(accent.Lightness() - 4).WithAlpha(0.3).Hexa()
	result["glassy_player0_selection"] = surface2.WithLightness(surface2.Lightness() - 16).WithAlpha(0.8).Hexa()
	result["glassy_ignored_background"] = Mix(overlay0, mantle, 0.1).Hex()
	result["glassy_modified_background"] = Mix(yellow, mantle, 0.1).Hex()
	result["glassy_renamed_background"] = Mix(sapphire, mantle, 0.1).Hex()
	result["glassy_info_background"] = Mix(overlay2, mantle, 0.1).Hex()
	result["glassy_warning_background"] = Mix(yellow, mantle, 0.1).Hex()
	result["glassy_error_background"] = Mix(red, mantle, 0.1).Hex()
	result["glassy_success_background"] = Mix(green, mantle, 0.1).Hex()
	result["glassy_unreachable_background"] = Mix(red, mantle, 0.1).Hex()

	// KvLibadwaita computed colors
	result["kv_main_widget_bg"] = Mix(base, surface0, 0.5).Hex()
	result["kv_scrollbar_slider"] = surface1.Hex()
	result["kv_menu_tearoff"] = surface2.Hex()
	result["kv_button_normal"] = Mix(base, surface0, 0.5).Hex()
	result["kv_button_hover"] = Mix(accent, surface0, 0.6).Hex()
	result["kv_button_pressed"] = Mix(accent, surface0, 0.4).Hex()
	result["kv_button_focus"] = Mix(accent, surface0, 0.3).Hex()
	result["kv_hover_stop"] = Mix(accent, overlay0, 0.5).Hex()
	result["kv_progress_pattern"] = Mix(accent, text, 0.92).Hex()
	result["kv_view_hover"] = Mix(accent, text, 0.8).Hex()
	result["kv_titlebar_inactive"] = Mix(overlay0, base, 0.5).Hex()
	result["kv_progress_indicator_text"] = Mix(overlay0, surface0, 0.5).Hex()
	result["kv_menu_indicator"] = Mix(overlay0, surface1, 0.5).Hex()
	result["kv_toolbar_indicator"] = Mix(overlay0, surface2, 0.5).Hex()
	result["kv_dial_notches"] = Mix(overlay0, surface0, 0.3).Hex()
	result["kv_pagecolor"] = Mix(overlay0, surface1, 0.3).Hex()
	result["kv_border_color"] = Mix(overlay0, surface2, 0.3).Hex()
	result["kv_tooltip_border"] = Mix(overlay1, surface0, 0.3).Hex()
	result["kv_size_grip"] = Mix(overlay1, overlay2, 0.5).Hex()
	result["kv_tree_expander"] = Mix(overlay2, subtext0, 0.5).Hex()
	result["kv_background_light"] = Mix(base, text, 0.95).Hex()
	result["kv_background_brighter"] = Mix(base, text, 0.9).Hex()
	result["kv_view_text"] = Mix(text, base, 0.7).Hex()
	result["kv_alt_base"] = Mix(base, text, 0.98).Hex()
	result["kv_mid_light"] = Mix(surface0, mantle, 0.5).Hex()
	result["kv_mid"] = Mix(mantle, base, 0.5).Hex()
	result["kv_progress_indicator"] = Mix(text, overlay0, 0.5).Hex()
	result["kv_menu_text"] = Mix(text, subtext0, 0.5).Hex()
	result["kv_link_visited"] = Mix(accent, text, 0.85).Hex()
	result["kv_input_bg"] = base.Hex()
	result["kv_input_border"] = surface1.Hex()
	result["kv_input_border_focus"] = accent.Hex()
	// Accent shades track the accent's OKLCH lightness so the derived deep/soft
	// tokens keep their previous appearance now that lightness is perceptual.
	result["kv_accent_soft"] = accent.WithLightness(91 + 40*(accent.NOKLCH().L-0.775)).WithSaturationL(60).Hex()
	result["kv_accent_deep"] = accent.WithLightness(135*accent.NOKLCH().L - 48.3).WithSaturationL(99).Hex()
	result["kv_warning_bg"] = teal.WithLightness(61.4).WithSaturationL(90).Hex()
	result["kv_warning_fg"] = teal.WithLightness(28.2).WithSaturationL(81).Hex()
	result["kv_success_bg"] = peach.WithLightness(70 * peach.NOKLCH().L).WithSaturationL(98).Hex()
	result["kv_success_fg"] = peach.WithLightness(15).WithSaturationL(88).Hex()
	result["kv_focus_inactive"] = base.WithAlpha(0x66 / 255.0).Hexa()

	black := Color{R: 0, G: 0, B: 0, A: 1}
	result["selection_text"] = "#ffffff"
	result["selection_bg"] = Mix(accent, black, 0.58).Hex()
	result["selection_bg_disabled"] = Mix(accent, black, 0.4).Hex()

	return result
}
