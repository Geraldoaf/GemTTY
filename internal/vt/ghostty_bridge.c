#include "ghostty_bridge.h"
#include <stdlib.h>
#include <string.h>

extern void goOnWritePty(uintptr_t handle, const uint8_t* data, size_t len);
extern void goOnBell(uintptr_t handle);
extern void goOnReset(uintptr_t handle);
extern void goOnTitleChanged(uintptr_t handle);
extern void goOnPwdChanged(uintptr_t handle);
extern void goOnClipboardWrite(uintptr_t handle, int location, const uint8_t* data, size_t len);
extern void goOnProgress(uintptr_t handle, int state, int progress);
extern void goOnNotification(uintptr_t handle, const uint8_t* title, size_t title_len, const uint8_t* body, size_t body_len);

static void cb_write_pty(GhosttyTerminal term, void* userdata, const uint8_t* data, size_t len) {
    (void)term;
    goOnWritePty((uintptr_t)userdata, data, len);
}

static void cb_bell(GhosttyTerminal term, void* userdata) {
    (void)term;
    goOnBell((uintptr_t)userdata);
}

static void cb_reset(GhosttyTerminal term, void* userdata) {
    (void)term;
    goOnReset((uintptr_t)userdata);
}

static void cb_title_changed(GhosttyTerminal term, void* userdata) {
    (void)term;
    goOnTitleChanged((uintptr_t)userdata);
}

static void cb_pwd_changed(GhosttyTerminal term, void* userdata) {
    (void)term;
    goOnPwdChanged((uintptr_t)userdata);
}

static void cb_clipboard_write(GhosttyTerminal term, void* userdata, const GhosttyClipboardWrite* write) {
    (void)term;
    if (write == NULL) {
        return;
    }
    const uint8_t* data = NULL;
    size_t len = 0;
    if (write->contents != NULL && write->contents_len > 0) {
        data = (const uint8_t*)write->contents[0].data.ptr;
        len = write->contents[0].data.len;
    }
    goOnClipboardWrite((uintptr_t)userdata, (int)write->location, data, len);
    if (write->reply != NULL) {
        GhosttyClipboardWriteReply reply = GHOSTTY_INIT_SIZED(GhosttyClipboardWriteReply);
        reply.result = GHOSTTY_CLIPBOARD_WRITE_RESULT_SUCCESS;
        reply.remember = false;
        write->reply(write, &reply);
    }
}

static void cb_progress_report(GhosttyTerminal term, void* userdata, const GhosttyTerminalProgressReport* report) {
    (void)term;
    if (report == NULL) {
        return;
    }
    goOnProgress((uintptr_t)userdata, (int)report->state, (int)report->progress);
}

static void cb_desktop_notification(GhosttyTerminal term, void* userdata, const GhosttyTerminalDesktopNotification* n) {
    (void)term;
    if (n == NULL) {
        return;
    }
    goOnNotification(
        (uintptr_t)userdata,
        n->title.ptr, n->title.len,
        n->body.ptr, n->body.len
    );
}

void gemtty_set_callbacks(GhosttyTerminal term, uintptr_t handle) {
    ghostty_terminal_set(term, GHOSTTY_TERMINAL_OPT_USERDATA, (void*)handle);
    ghostty_terminal_set(term, GHOSTTY_TERMINAL_OPT_WRITE_PTY, (const void*)cb_write_pty);
    ghostty_terminal_set(term, GHOSTTY_TERMINAL_OPT_BELL, (const void*)cb_bell);
    ghostty_terminal_set(term, GHOSTTY_TERMINAL_OPT_RESET, (const void*)cb_reset);
    ghostty_terminal_set(term, GHOSTTY_TERMINAL_OPT_TITLE_CHANGED, (const void*)cb_title_changed);
    ghostty_terminal_set(term, GHOSTTY_TERMINAL_OPT_PWD_CHANGED, (const void*)cb_pwd_changed);
    ghostty_terminal_set(term, GHOSTTY_TERMINAL_OPT_CLIPBOARD_WRITE, (const void*)cb_clipboard_write);
    ghostty_terminal_set(term, GHOSTTY_TERMINAL_OPT_PROGRESS_REPORT, (const void*)cb_progress_report);
    ghostty_terminal_set(term, GHOSTTY_TERMINAL_OPT_DESKTOP_NOTIFICATION, (const void*)cb_desktop_notification);
}

static inline uint32_t encode_color(GhosttyStyleColor sc, uint32_t def_color) {
    switch (sc.tag) {
    case GHOSTTY_STYLE_COLOR_PALETTE:
        return 0x02000000u | (uint32_t)sc.value.palette;
    case GHOSTTY_STYLE_COLOR_RGB:
        return 0x03000000u |
               ((uint32_t)sc.value.rgb.r << 16) |
               ((uint32_t)sc.value.rgb.g << 8) |
               (uint32_t)sc.value.rgb.b;
    default:
        return def_color;
    }
}

static inline void apply_style(GemttyCell* dst, const GhosttyStyle* style) {
    dst->fg = encode_color(style->fg_color, 0x00000000u);
    if (dst->bg == 0x01000000u) {
        dst->bg = encode_color(style->bg_color, 0x01000000u);
    }
    if (style->flags & GHOSTTY_STYLE_FLAG_BOLD)          dst->attr |= (1u << 0);
    if (style->flags & GHOSTTY_STYLE_FLAG_FAINT)         dst->attr |= (1u << 1);
    if (style->flags & GHOSTTY_STYLE_FLAG_ITALIC)        dst->attr |= (1u << 2);
    int ul = GHOSTTY_STYLE_UNDERLINE(*style);
    if (ul != 0) {
        dst->attr |= (1u << 3);
        dst->underline_style = (uint8_t)ul;
    }
    if (style->underline_color.tag != GHOSTTY_STYLE_COLOR_NONE) {
        dst->has_underline_color = 1;
        dst->underline_color = encode_color(style->underline_color, 0x00000000u);
    }
    if (style->flags & GHOSTTY_STYLE_FLAG_BLINK)         dst->attr |= (1u << 4);
    if (style->flags & GHOSTTY_STYLE_FLAG_INVERSE)       dst->attr |= (1u << 5);
    if (style->flags & GHOSTTY_STYLE_FLAG_INVISIBLE)     dst->attr |= (1u << 6);
    if (style->flags & GHOSTTY_STYLE_FLAG_STRIKETHROUGH) dst->attr |= (1u << 7);
}

int gemtty_sync_render_state(
    GhosttyRenderState rs,
    GhosttyTerminal term,
    GhosttyRenderStateRowIterator row_iter,
    GhosttyRenderStateRowCells row_cells,
    GemttyCell* out_cells,
    uint32_t cap,
    uint16_t* out_cols,
    uint16_t* out_rows,
    bool* out_password_input
) {
    if (ghostty_render_state_update(rs, term) != GHOSTTY_SUCCESS) {
        return -1;
    }

    uint16_t cols = 0, rows = 0;
    ghostty_render_state_get(rs, GHOSTTY_RENDER_STATE_DATA_COLS, &cols);
    ghostty_render_state_get(rs, GHOSTTY_RENDER_STATE_DATA_ROWS, &rows);
    *out_cols = cols;
    *out_rows = rows;

    if (out_password_input != NULL) {
        bool pw = false;
        ghostty_render_state_get(rs, GHOSTTY_RENDER_STATE_DATA_CURSOR_PASSWORD_INPUT, &pw);
        *out_password_input = pw;
    }

    uint32_t total = (uint32_t)cols * (uint32_t)rows;
    if (total == 0 || total > cap || out_cells == NULL) {
        return 0;
    }

    if (ghostty_render_state_get(rs, GHOSTTY_RENDER_STATE_DATA_ROW_ITERATOR, &row_iter) != GHOSTTY_SUCCESS) {
        return -1;
    }

    uint32_t y = 0;
    while (ghostty_render_state_row_iterator_next(row_iter) && y < rows) {
        if (ghostty_render_state_row_get(row_iter, GHOSTTY_RENDER_STATE_ROW_DATA_CELLS, &row_cells) != GHOSTTY_SUCCESS) {
            y++;
            continue;
        }
        uint32_t x = 0;
        while (ghostty_render_state_row_cells_next(row_cells) && x < cols) {
            GemttyCell* dst = &out_cells[y * cols + x];
            memset(dst, 0, sizeof(*dst));
            dst->fg = 0x00000000u; // ColorDefaultFG
            dst->bg = 0x01000000u; // ColorDefaultBG

            GhosttyCell raw = 0;
            if (ghostty_render_state_row_cells_get(row_cells, GHOSTTY_RENDER_STATE_ROW_CELLS_DATA_RAW, &raw) == GHOSTTY_SUCCESS) {
                uint32_t cp = 0;
                ghostty_cell_get(raw, GHOSTTY_CELL_DATA_CODEPOINT, &cp);
                dst->codepoint = cp;

                GhosttyCellWide wide = GHOSTTY_CELL_WIDE_NARROW;
                ghostty_cell_get(raw, GHOSTTY_CELL_DATA_WIDE, &wide);
                if (wide == GHOSTTY_CELL_WIDE_WIDE) {
                    dst->attr |= (1u << 8); // AttrWide
                } else if (wide == GHOSTTY_CELL_WIDE_SPACER_TAIL) {
                    dst->attr |= (1u << 9); // AttrWideContinuation
                }

                bool has_link = false;
                ghostty_cell_get(raw, GHOSTTY_CELL_DATA_HAS_HYPERLINK, &has_link);
                dst->has_hyperlink = has_link ? 1 : 0;

                GhosttyCellContentTag ctag = GHOSTTY_CELL_CONTENT_CODEPOINT;
                ghostty_cell_get(raw, GHOSTTY_CELL_DATA_CONTENT_TAG, &ctag);
                if (ctag == GHOSTTY_CELL_CONTENT_CODEPOINT_GRAPHEME) {
                    GhosttyBuffer gbuf = { .ptr = dst->grapheme_utf8, .cap = sizeof(dst->grapheme_utf8), .len = 0 };
                    if (ghostty_render_state_row_cells_get(row_cells, GHOSTTY_RENDER_STATE_ROW_CELLS_DATA_GRAPHEMES_UTF8, &gbuf) == GHOSTTY_SUCCESS && gbuf.len > 0 && gbuf.len <= sizeof(dst->grapheme_utf8)) {
                        dst->grapheme_bytes = (uint8_t)gbuf.len;
                    }
                } else if (ctag == GHOSTTY_CELL_CONTENT_BG_COLOR_PALETTE) {
                    GhosttyColorPaletteIndex idx = 0;
                    ghostty_cell_get(raw, GHOSTTY_CELL_DATA_COLOR_PALETTE, &idx);
                    dst->bg = 0x02000000u | (uint32_t)idx;
                    dst->codepoint = 0;
                } else if (ctag == GHOSTTY_CELL_CONTENT_BG_COLOR_RGB) {
                    GhosttyColorRgb rgb = {0, 0, 0};
                    ghostty_cell_get(raw, GHOSTTY_CELL_DATA_COLOR_RGB, &rgb);
                    dst->bg = 0x03000000u | ((uint32_t)rgb.r << 16) | ((uint32_t)rgb.g << 8) | (uint32_t)rgb.b;
                    dst->codepoint = 0;
                }
            }

            bool has_style = false;
            if (ghostty_render_state_row_cells_get(row_cells, GHOSTTY_RENDER_STATE_ROW_CELLS_DATA_HAS_STYLING, &has_style) == GHOSTTY_SUCCESS && has_style) {
                GhosttyStyle style;
                if (ghostty_render_state_row_cells_get(row_cells, GHOSTTY_RENDER_STATE_ROW_CELLS_DATA_STYLE, &style) == GHOSTTY_SUCCESS) {
                    apply_style(dst, &style);
                }
            }
            x++;
        }
        y++;
    }
    return 0;
}

static inline bool query_mode(GhosttyTerminal term, GhosttyMode mode) {
    GhosttyTerminalModeConfig cfg = { .mode = mode, .value = false };
    if (ghostty_terminal_get(term, GHOSTTY_TERMINAL_DATA_MODE, &cfg) != GHOSTTY_SUCCESS) {
        return false;
    }
    return cfg.value;
}

uint32_t gemtty_get_mode_flags(GhosttyTerminal term) {
    uint32_t flags = 0;
    GhosttyTerminalScreen scr = GHOSTTY_TERMINAL_SCREEN_PRIMARY;
    if (ghostty_terminal_get(term, GHOSTTY_TERMINAL_DATA_ACTIVE_SCREEN, &scr) == GHOSTTY_SUCCESS &&
        scr == GHOSTTY_TERMINAL_SCREEN_ALTERNATE) {
        flags |= (1u << 0); // ModeAltScreen
    }
    if (query_mode(term, GHOSTTY_MODE_CURSOR_KEYS))        flags |= (1u << 1); // ModeAppCursor
    if (query_mode(term, GHOSTTY_MODE_BRACKETED_PASTE))    flags |= (1u << 2); // ModeBracketedPaste
    if (query_mode(term, GHOSTTY_MODE_MOUSE_EVENT_NORMAL)) flags |= (1u << 3); // ModeMouseButton
    if (query_mode(term, GHOSTTY_MODE_MOUSE_EVENT_BUTTON)) flags |= (1u << 4); // ModeMouseMotion
    if (query_mode(term, GHOSTTY_MODE_MOUSE_EVENT_ANY))    flags |= (1u << 5); // ModeMouseAny
    if (query_mode(term, GHOSTTY_MODE_MOUSE_FORMAT_SGR))   flags |= (1u << 6); // ModeMouseSGR
    if (query_mode(term, GHOSTTY_MODE_SYNCHRONIZED_OUTPUT))flags |= (1u << 7); // ModeSyncOutput
    return flags;
}

void gemtty_get_cursor(GhosttyTerminal term, uint16_t* x, uint16_t* y, bool* visible) {
    *x = 0;
    *y = 0;
    *visible = true;
    ghostty_terminal_get(term, GHOSTTY_TERMINAL_DATA_CURSOR_X, x);
    ghostty_terminal_get(term, GHOSTTY_TERMINAL_DATA_CURSOR_Y, y);
    ghostty_terminal_get(term, GHOSTTY_TERMINAL_DATA_CURSOR_VISIBLE, visible);
}

void gemtty_get_title(GhosttyTerminal term, const char** ptr, size_t* len) {
    GhosttyString s = { .ptr = NULL, .len = 0 };
    ghostty_terminal_get(term, GHOSTTY_TERMINAL_DATA_TITLE, &s);
    *ptr = (const char*)s.ptr;
    *len = s.len;
}

void gemtty_get_pwd(GhosttyTerminal term, const char** ptr, size_t* len) {
    GhosttyString s = { .ptr = NULL, .len = 0 };
    ghostty_terminal_get(term, GHOSTTY_TERMINAL_DATA_PWD, &s);
    *ptr = (const char*)s.ptr;
    *len = s.len;
}

uint32_t gemtty_get_scrollback_rows(GhosttyTerminal term) {
    size_t rows = 0;
    ghostty_terminal_get(term, GHOSTTY_TERMINAL_DATA_SCROLLBACK_ROWS, &rows);
    return (uint32_t)rows;
}

uint32_t gemtty_get_total_rows(GhosttyTerminal term) {
    size_t rows = 0;
    ghostty_terminal_get(term, GHOSTTY_TERMINAL_DATA_TOTAL_ROWS, &rows);
    return (uint32_t)rows;
}

uint32_t gemtty_get_scroll_offset(GhosttyTerminal term) {
    GhosttyTerminalScrollbar sb = {0, 0, 0};
    if (ghostty_terminal_get(term, GHOSTTY_TERMINAL_DATA_SCROLLBAR, &sb) != GHOSTTY_SUCCESS) {
        return 0;
    }
    if (sb.total <= sb.len || sb.offset >= sb.total - sb.len) {
        return 0;
    }
    return (uint32_t)((sb.total - sb.len) - sb.offset);
}

void gemtty_scroll_viewport_delta(GhosttyTerminal term, intptr_t delta) {
    GhosttyTerminalScrollViewport sv;
    sv.tag = GHOSTTY_TERMINAL_SCROLL_VIEWPORT_DELTA;
    sv.value.delta = delta;
    ghostty_terminal_scroll_viewport(term, sv);
}

void gemtty_scroll_viewport_top(GhosttyTerminal term) {
    GhosttyTerminalScrollViewport sv;
    sv.tag = GHOSTTY_TERMINAL_SCROLL_VIEWPORT_TOP;
    ghostty_terminal_scroll_viewport(term, sv);
}

void gemtty_scroll_viewport_bottom(GhosttyTerminal term) {
    GhosttyTerminalScrollViewport sv;
    sv.tag = GHOSTTY_TERMINAL_SCROLL_VIEWPORT_BOTTOM;
    ghostty_terminal_scroll_viewport(term, sv);
}

void gemtty_scroll_viewport_prompt(GhosttyTerminal term, intptr_t delta) {
    GhosttyTerminalScrollViewport sv;
    sv.tag = GHOSTTY_TERMINAL_SCROLL_VIEWPORT_DELTA_PROMPT;
    sv.value.delta_prompt = delta;
    ghostty_terminal_scroll_viewport(term, sv);
}

void gemtty_set_scrollback_max_lines(GhosttyTerminal term, size_t max_lines) {
    if (term == NULL) {
        return;
    }
    ghostty_terminal_set(term, GHOSTTY_TERMINAL_OPT_SCROLLBACK_MAX_LINES, &max_lines);
}

int gemtty_read_screen_row(GhosttyTerminal term, uint32_t abs_row, uint16_t cols, GemttyCell* out_cells) {
    if (term == NULL || out_cells == NULL || cols == 0) {
        return -1;
    }
    for (uint16_t x = 0; x < cols; x++) {
        GemttyCell* dst = &out_cells[x];
        memset(dst, 0, sizeof(*dst));
        dst->fg = 0x00000000u;
        dst->bg = 0x01000000u;

        GhosttyPoint pt;
        pt.tag = GHOSTTY_POINT_TAG_SCREEN;
        pt.value.coordinate.x = x;
        pt.value.coordinate.y = abs_row;

        GhosttyGridRef ref = {0};
        if (ghostty_terminal_grid_ref(term, pt, &ref) != GHOSTTY_SUCCESS) {
            continue;
        }

        GhosttyCell raw = 0;
        if (ghostty_grid_ref_cell(&ref, &raw) == GHOSTTY_SUCCESS) {
            uint32_t cp = 0;
            ghostty_cell_get(raw, GHOSTTY_CELL_DATA_CODEPOINT, &cp);
            dst->codepoint = cp;

            GhosttyCellWide wide = GHOSTTY_CELL_WIDE_NARROW;
            ghostty_cell_get(raw, GHOSTTY_CELL_DATA_WIDE, &wide);
            if (wide == GHOSTTY_CELL_WIDE_WIDE) {
                dst->attr |= (1u << 8);
            } else if (wide == GHOSTTY_CELL_WIDE_SPACER_TAIL) {
                dst->attr |= (1u << 9);
            }

            bool has_link = false;
            ghostty_cell_get(raw, GHOSTTY_CELL_DATA_HAS_HYPERLINK, &has_link);
            dst->has_hyperlink = has_link ? 1 : 0;

            GhosttyCellContentTag ctag = GHOSTTY_CELL_CONTENT_CODEPOINT;
            ghostty_cell_get(raw, GHOSTTY_CELL_DATA_CONTENT_TAG, &ctag);
            if (ctag == GHOSTTY_CELL_CONTENT_BG_COLOR_PALETTE) {
                GhosttyColorPaletteIndex idx = 0;
                ghostty_cell_get(raw, GHOSTTY_CELL_DATA_COLOR_PALETTE, &idx);
                dst->bg = 0x02000000u | (uint32_t)idx;
                dst->codepoint = 0;
            } else if (ctag == GHOSTTY_CELL_CONTENT_BG_COLOR_RGB) {
                GhosttyColorRgb rgb = {0, 0, 0};
                ghostty_cell_get(raw, GHOSTTY_CELL_DATA_COLOR_RGB, &rgb);
                dst->bg = 0x03000000u | ((uint32_t)rgb.r << 16) | ((uint32_t)rgb.g << 8) | (uint32_t)rgb.b;
                dst->codepoint = 0;
            }
        }

        GhosttyStyle style;
        if (ghostty_grid_ref_style(&ref, &style) == GHOSTTY_SUCCESS) {
            apply_style(dst, &style);
        }
    }
    return 0;
}

size_t gemtty_encode_key(
    GhosttyKeyEncoder enc,
    GhosttyKeyEvent ev,
    GhosttyTerminal term,
    uint32_t key,
    uint32_t mods,
    uint32_t action,
    uint32_t unshifted_cp,
    const char* utf8_ptr,
    size_t utf8_len,
    uint8_t* out_buf,
    size_t out_cap
) {
    if (enc == NULL || ev == NULL || out_buf == NULL || out_cap == 0) {
        return 0;
    }
    if (term != NULL) {
        ghostty_key_encoder_set_from_terminal(enc, term);
    }
    ghostty_key_event_set_action(ev, (GhosttyKeyAction)action);
    ghostty_key_event_set_key(ev, (GhosttyKey)key);
    ghostty_key_event_set_mods(ev, (GhosttyMods)mods);
    ghostty_key_event_set_consumed_mods(ev, 0);
    ghostty_key_event_set_composing(ev, false);
    ghostty_key_event_set_unshifted_codepoint(ev, unshifted_cp);
    GhosttyString utf8 = { .ptr = (const uint8_t*)utf8_ptr, .len = utf8_len };
    ghostty_key_event_set_utf8(ev, utf8);

    size_t written = 0;
    if (ghostty_key_encoder_encode(enc, ev, out_buf, out_cap, &written) != GHOSTTY_SUCCESS) {
        return 0;
    }
    return written;
}

size_t gemtty_encode_mouse(
    GhosttyMouseEncoder enc,
    GhosttyMouseEvent ev,
    GhosttyTerminal term,
    uint32_t action,
    int32_t button,
    uint32_t mods,
    float x_px,
    float y_px,
    uint32_t screen_w,
    uint32_t screen_h,
    uint32_t cell_w,
    uint32_t cell_h,
    bool any_button_pressed,
    uint8_t* out_buf,
    size_t out_cap
) {
    if (enc == NULL || ev == NULL || term == NULL || out_buf == NULL || out_cap == 0) {
        return 0;
    }
    ghostty_mouse_encoder_set_from_terminal(enc, term);
    GhosttyMouseEncoderSize sz = GHOSTTY_INIT_SIZED(GhosttyMouseEncoderSize);
    sz.screen_width = screen_w;
    sz.screen_height = screen_h;
    sz.cell_width = cell_w > 0 ? cell_w : 1;
    sz.cell_height = cell_h > 0 ? cell_h : 1;
    ghostty_mouse_encoder_set(enc, GHOSTTY_MOUSE_ENCODER_OPT_SIZE, &sz);
    ghostty_mouse_encoder_set(enc, GHOSTTY_MOUSE_ENCODER_OPT_ANY_BUTTON_PRESSED, &any_button_pressed);

    ghostty_mouse_event_set_action(ev, (GhosttyMouseAction)action);
    if (button >= 0) {
        ghostty_mouse_event_set_button(ev, (GhosttyMouseButton)button);
    } else {
        ghostty_mouse_event_clear_button(ev);
    }
    ghostty_mouse_event_set_mods(ev, (GhosttyMods)mods);
    GhosttyMousePosition pos = { .x = x_px, .y = y_px };
    ghostty_mouse_event_set_position(ev, pos);

    size_t written = 0;
    if (ghostty_mouse_encoder_encode(enc, ev, out_buf, out_cap, &written) != GHOSTTY_SUCCESS) {
        return 0;
    }
    return written;
}

bool gemtty_paste_is_safe(const char* data, size_t len) {
    return ghostty_paste_is_safe(data, len);
}

size_t gemtty_paste_encode(const char* data, size_t len, bool bracketed, uint8_t* out_buf, size_t out_cap) {
    size_t written = 0;
    if (ghostty_paste_encode((char*)data, len, bracketed, (char*)out_buf, out_cap, &written) != GHOSTTY_SUCCESS) {
        return 0;
    }
    return written;
}

size_t gemtty_focus_encode(bool focused, uint8_t* out_buf, size_t out_cap) {
    size_t written = 0;
    GhosttyFocusEvent ev = focused ? GHOSTTY_FOCUS_GAINED : GHOSTTY_FOCUS_LOST;
    if (ghostty_focus_encode(ev, out_buf, out_cap, &written) != GHOSTTY_SUCCESS) {
        return 0;
    }
    return written;
}

size_t gemtty_color_scheme_encode(bool dark, uint8_t* out_buf, size_t out_cap) {
    size_t written = 0;
    GhosttyColorScheme scheme = dark ? GHOSTTY_COLOR_SCHEME_DARK : GHOSTTY_COLOR_SCHEME_LIGHT;
    if (ghostty_color_scheme_report_encode(scheme, out_buf, out_cap, &written) != GHOSTTY_SUCCESS) {
        return 0;
    }
    return written;
}

int gemtty_get_mouse_shape(GhosttyTerminal term) {
    GhosttyMouseShape shape = GHOSTTY_MOUSE_SHAPE_DEFAULT;
    if (ghostty_terminal_get(term, GHOSTTY_TERMINAL_DATA_MOUSE_SHAPE, &shape) != GHOSTTY_SUCCESS) {
        return 0;
    }
    return (int)shape;
}

int gemtty_format_plain(GhosttyTerminal term, uint8_t** out_ptr, size_t* out_len) {
    if (term == NULL || out_ptr == NULL || out_len == NULL) {
        return -1;
    }
    GhosttyFormatter fmt = NULL;
    if (ghostty_formatter_terminal_new(NULL, &fmt, term) != GHOSTTY_SUCCESS) {
        return -1;
    }
    GhosttyResult res = ghostty_formatter_format_alloc(fmt, NULL, out_ptr, out_len);
    ghostty_formatter_free(fmt);
    return (res == GHOSTTY_SUCCESS) ? 0 : -1;
}

void gemtty_free_buf(void* ptr) {
    free(ptr);
}

size_t gemtty_search_count(GhosttyTerminal term, const char* needle, size_t needle_len) {
    if (term == NULL || needle == NULL || needle_len == 0) {
        return 0;
    }
    GhosttySearch search = NULL;
    if (ghostty_search_new(NULL, &search, term) != GHOSTTY_SUCCESS) {
        return 0;
    }
    GhosttyString s = { .ptr = (const uint8_t*)needle, .len = needle_len };
    if (ghostty_search_set(search, GHOSTTY_SEARCH_OPT_NEEDLE, &s) != GHOSTTY_SUCCESS) {
        ghostty_search_free(search);
        return 0;
    }
    ghostty_search_run(search);
    size_t total = 0;
    ghostty_search_get(search, GHOSTTY_SEARCH_DATA_TOTAL_MATCHES, &total);
    ghostty_search_free(search);
    return total;
}
