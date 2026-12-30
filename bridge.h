/* What Go needs besides dtl.h: fewer and simpler calls. */
#ifndef DTL_BRIDGE_H
#define DTL_BRIDGE_H

#include "dtl.h"

/* Everything about one value, so that Go can read it with one call. */
typedef struct {
    int kind;
    bool boolean;
    /* The contents of text or bytes. Numbers are given as
     * text, and regexes as JSON. */
    const char *text;
    size_t length; /* Also of an array or object. */
    const char *key_text;
    size_t key_length;
    const dtl_value *value;
    /* These are freed by the next call that fills the view, or bridge_clear(). */
    dtl_value *owned, *key, *as_text;
} dtl_view;

void bridge_look(const dtl_value *value, dtl_view *view);
void bridge_item(const dtl_value *array, size_t index, dtl_view *view);
void bridge_field(const dtl_value *object, size_t index, dtl_view *view);
void bridge_clear(dtl_view *view);

/* Go identifies its own data by a number, called a handle. These set functions
 * of Go that are called with one. */
bool bridge_register(dtl_engine *engine, const char *name, size_t length, dtl_kind kind,
                     uintptr_t handle);
void bridge_set_data(dtl_options *options, uintptr_t handle);
void bridge_set_debug(dtl_options *options, uintptr_t handle);
void bridge_set_warn(dtl_options *options, uintptr_t handle);
void bridge_set_clock(dtl_options *options, uintptr_t handle);
void bridge_set_random(dtl_options *options, uintptr_t handle);
dtl_value *bridge_apply_host(const dtl_engine *engine, uintptr_t handle,
                             const dtl_value *transforms, const char *name, size_t name_length,
                             const dtl_options *options, dtl_error **error);

#endif
