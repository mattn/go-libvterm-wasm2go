/* The functions the Go package calls, with integers and pointers only: how
 * structs are passed and bit-fields are laid out stays inside C.
 * There is one terminal in each instance of the engine. */
#include <stdlib.h>
#include <string.h>
#include <vterm.h>

#define EXPORT(name) __attribute__((export_name(#name))) name
#define IMPORT(name) __attribute__((import_module("env"), import_name(#name))) name

int IMPORT(on_damage)(int start_row, int end_row, int start_col, int end_col);
int IMPORT(on_moverect)(int dsr, int der, int dsc, int dec, int ssr, int ser, int ssc, int sec);
int IMPORT(on_movecursor)(int row, int col, int oldrow, int oldcol, int visible);
int IMPORT(on_bell)(void);
int IMPORT(on_resize)(int rows, int cols);

static int damage(VTermRect r, void *user)
{
  return on_damage(r.start_row, r.end_row, r.start_col, r.end_col);
}

static int moverect(VTermRect d, VTermRect s, void *user)
{
  return on_moverect(d.start_row, d.end_row, d.start_col, d.end_col,
                     s.start_row, s.end_row, s.start_col, s.end_col);
}

static int movecursor(VTermPos pos, VTermPos old, int visible, void *user)
{
  return on_movecursor(pos.row, pos.col, old.row, old.col, visible);
}

static int bell(void *user) { return on_bell(); }

static int resize(int rows, int cols, void *user) { return on_resize(rows, cols); }

static const VTermScreenCallbacks callbacks = {
  .damage     = damage,
  .moverect   = moverect,
  .movecursor = movecursor,
  .bell       = bell,
  .resize     = resize,
};

/* libvterm does not check for NULL, and address 0 can be written to in wasm:
 * stop instead of corrupting the memory. */
static void *alloc(size_t size, void *data)
{
  void *p = calloc(1, size);
  if(!p)
    __builtin_trap();
  return p;
}

static void dealloc(void *p, void *data) { free(p); }

static VTermAllocatorFunctions allocator = { alloc, dealloc };

static VTerm *vt;
static VTermState *state;
static VTermScreen *screen;

void EXPORT(term_new)(int rows, int cols)
{
  vt = vterm_new_with_allocator(rows, cols, &allocator, NULL);
  screen = vterm_obtain_screen(vt);
  state = vterm_obtain_state(vt);
  vterm_screen_set_callbacks(screen, &callbacks, NULL);
}

void *EXPORT(buf_new)(size_t size) { return alloc(size, NULL); }
void EXPORT(buf_free)(void *p) { free(p); }

int EXPORT(term_rows)(void) { int r, c; vterm_get_size(vt, &r, &c); return r; }
int EXPORT(term_cols)(void) { int r, c; vterm_get_size(vt, &r, &c); return c; }
void EXPORT(term_set_size)(int rows, int cols) { vterm_set_size(vt, rows, cols); }
int EXPORT(term_get_utf8)(void) { return vterm_get_utf8(vt); }
void EXPORT(term_set_utf8)(int v) { vterm_set_utf8(vt, v); }
size_t EXPORT(term_write)(const char *p, size_t len) { return vterm_input_write(vt, p, len); }
size_t EXPORT(term_read)(char *p, size_t len) { return vterm_output_read(vt, p, len); }
void EXPORT(term_start_paste)(void) { vterm_keyboard_start_paste(vt); }
void EXPORT(term_end_paste)(void) { vterm_keyboard_end_paste(vt); }

void EXPORT(screen_flush)(void) { vterm_screen_flush_damage(screen); }
void EXPORT(screen_reset)(int hard) { vterm_screen_reset(screen, hard); }
void EXPORT(screen_enable_altscreen)(int v) { vterm_screen_enable_altscreen(screen, v); }

int EXPORT(screen_is_eol)(int row, int col)
{
  return vterm_screen_is_eol(screen, (VTermPos){ row, col });
}

size_t EXPORT(screen_get_chars)(uint32_t *p, size_t len, int sr, int er, int sc, int ec)
{
  return vterm_screen_get_chars(screen, p, len, (VTermRect){ sr, er, sc, ec });
}

/* A color as type | red or index << 8 | green << 16 | blue << 24. */
static uint32_t pack(const VTermColor *c)
{
  if(VTERM_COLOR_IS_INDEXED(c))
    return c->type | (uint32_t)c->indexed.idx << 8;
  return c->type | (uint32_t)c->rgb.red << 8 | (uint32_t)c->rgb.green << 16 | (uint32_t)c->rgb.blue << 24;
}

static VTermColor unpack(uint32_t v)
{
  VTermColor c;
  memset(&c, 0, sizeof c);
  if(v & VTERM_COLOR_INDEXED)
    vterm_color_indexed(&c, v >> 8);
  else
    vterm_color_rgb(&c, v >> 8, v >> 16, v >> 24);
  c.type = v;
  return c;
}

static uint32_t rgb(VTermColor c)
{
  vterm_state_convert_color_to_rgb(state, &c);
  return pack(&c);
}

/* Writes the 6 characters, the width, 12 attributes, and the colors: as they
 * are and as RGB. */
int EXPORT(screen_get_cell)(int row, int col, uint32_t *out)
{
  VTermScreenCell c;
  memset(&c, 0, sizeof c);
  if(!vterm_screen_get_cell(screen, (VTermPos){ row, col }, &c))
    return 0;
  for(int i = 0; i < VTERM_MAX_CHARS_PER_CELL; i++)
    *out++ = c.chars[i];
  *out++ = c.width;
  *out++ = c.attrs.bold;
  *out++ = c.attrs.underline;
  *out++ = c.attrs.italic;
  *out++ = c.attrs.blink;
  *out++ = c.attrs.reverse;
  *out++ = c.attrs.conceal;
  *out++ = c.attrs.strike;
  *out++ = c.attrs.font;
  *out++ = c.attrs.dwl;
  *out++ = c.attrs.dhl;
  *out++ = c.attrs.small;
  *out++ = c.attrs.baseline;
  *out++ = pack(&c.fg);
  *out++ = pack(&c.bg);
  *out++ = rgb(c.fg);
  *out++ = rgb(c.bg);
  return 1;
}

uint32_t EXPORT(state_to_rgb)(uint32_t v) { return rgb(unpack(v)); }

void EXPORT(state_set_default_colors)(uint32_t f, uint32_t b)
{
  VTermColor fg = unpack(f), bg = unpack(b);
  vterm_state_set_default_colors(state, &fg, &bg);
}

uint32_t EXPORT(state_get_default_color)(int background)
{
  VTermColor fg, bg;
  vterm_state_get_default_colors(state, &fg, &bg);
  return pack(background ? &bg : &fg);
}

void EXPORT(state_set_palette_color)(int index, uint32_t v)
{
  VTermColor c = unpack(v);
  vterm_state_set_palette_color(state, index, &c);
}

uint32_t EXPORT(state_get_palette_color)(int index)
{
  VTermColor c;
  memset(&c, 0, sizeof c);
  vterm_state_get_palette_color(state, index, &c);
  return pack(&c);
}

// What wasi-libc needs for stderr, which libvterm does not write to. With
// these no WASI is imported, and wasm2go does not add its WASI runtime.
// build.sh links them with --wrap.
#include <wasi/api.h>

__wasi_errno_t __wrap___wasi_clock_time_get(__wasi_clockid_t id, __wasi_timestamp_t precision, __wasi_timestamp_t *t)
{
  return __WASI_ERRNO_NOSYS;
}

__wasi_errno_t __wrap___wasi_fd_close(__wasi_fd_t fd)
{
  return __WASI_ERRNO_NOSYS;
}

__wasi_errno_t __wrap___wasi_fd_seek(__wasi_fd_t fd, __wasi_filedelta_t offset, __wasi_whence_t whence, __wasi_filesize_t *pos)
{
  return __WASI_ERRNO_NOSYS;
}

__wasi_errno_t __wrap___wasi_fd_write(__wasi_fd_t fd, const __wasi_ciovec_t *iovs, size_t n, __wasi_size_t *written)
{
  return __WASI_ERRNO_NOSYS;
}
