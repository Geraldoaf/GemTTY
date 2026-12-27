#ifndef GEMTTY_GHOSTTY_BRIDGE_H
#define GEMTTY_GHOSTTY_BRIDGE_H

#include <ghostty/vt.h>
#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>

typedef struct {
    uint32_t codepoint;
    uint32_t fg;
    uint32_t bg;
    uint32_t underline_color;
    uint16_t attr;
    uint8_t  underline_style;
    uint8_t  has_underline_color;
    uint8_t  has_hyperlink;
    uint8_t  grapheme_bytes;
    uint8_t  grapheme_utf8[32];
} GemttyCell;

void gemtty_set_callbacks(GhosttyTerminal term, uintptr_t handle);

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
);

uint32_t gemtty_get_mode_flags(GhosttyTerminal term);
void gemtty_get_cursor(GhosttyTerminal term, uint16_t* x, uint16_t* y, bool* visible);
void gemtty_get_title(GhosttyTerminal term, const char** ptr, size_t* len);
void gemtty_get_pwd(GhosttyTerminal term, const char** ptr, size_t* len);
uint32_t gemtty_get_scrollback_rows(GhosttyTerminal term);
uint32_t gemtty_get_total_rows(GhosttyTerminal term);
uint32_t gemtty_get_scroll_offset(GhosttyTerminal term);
void gemtty_scroll_viewport_delta(GhosttyTerminal term, intptr_t delta);
void gemtty_scroll_viewport_top(GhosttyTerminal term);
void gemtty_scroll_viewport_bottom(GhosttyTerminal term);
void gemtty_scroll_viewport_prompt(GhosttyTerminal term, intptr_t delta);
void gemtty_set_scrollback_max_lines(GhosttyTerminal term, size_t max_lines);
int gemtty_read_screen_row(GhosttyTerminal term, uint32_t abs_row, uint16_t cols, GemttyCell* out_cells);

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
);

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
);

bool gemtty_paste_is_safe(const char* data, size_t len);
size_t gemtty_paste_encode(const char* data, size_t len, bool bracketed, uint8_t* out_buf, size_t out_cap);
size_t gemtty_focus_encode(bool focused, uint8_t* out_buf, size_t out_cap);
size_t gemtty_color_scheme_encode(bool dark, uint8_t* out_buf, size_t out_cap);
int gemtty_get_mouse_shape(GhosttyTerminal term);
int gemtty_format_plain(GhosttyTerminal term, uint8_t** out_ptr, size_t* out_len);
void gemtty_free_buf(void* ptr);
size_t gemtty_search_count(GhosttyTerminal term, const char* needle, size_t needle_len);

#endif
