#include "bridge.h"
#include "_cgo_export.h"

/* ---- Reading values ---- */

static void fill(const dtl_value *value, dtl_view *view) {
    view->value = value;
    view->kind = dtl_value_kind(value);
    switch (view->kind) {
    case DTL_BOOLEAN:
        view->boolean = dtl_value_boolean(value);
        break;
    case DTL_NUMBER:
        view->as_text = dtl_value_number_text(value);
        view->text = dtl_value_text(view->as_text, &view->length);
        break;
    case DTL_TEXT:
        view->text = dtl_value_text(value, &view->length);
        break;
    case DTL_BYTES:
        view->text = (const char *)dtl_value_bytes(value, &view->length);
        break;
    case DTL_REGEX:
        view->as_text = dtl_to_json(value);
        view->text = dtl_value_text(view->as_text, &view->length);
        break;
    default:
        view->length = dtl_value_length(value);
    }
}

void bridge_clear(dtl_view *view) {
    static const dtl_view empty;
    dtl_value_free(view->owned);
    dtl_value_free(view->key);
    dtl_value_free(view->as_text);
    *view = empty;
}

void bridge_look(const dtl_value *value, dtl_view *view) {
    bridge_clear(view);
    fill(value, view);
}

void bridge_item(const dtl_value *array, size_t index, dtl_view *view) {
    bridge_clear(view);
    view->owned = dtl_array_get(array, index);
    fill(view->owned, view);
}

void bridge_field(const dtl_value *object, size_t index, dtl_view *view) {
    bridge_clear(view);
    dtl_object_entry(object, index, &view->key, &view->owned);
    view->key_text = dtl_value_text(view->key, &view->key_length);
    fill(view->owned, view);
}

/* ---- Calling Go ---- */

static dtl_value *call_helper(void *data, dtl_call *call, const dtl_value *const *args,
                              size_t count) {
    uintptr_t run = (uintptr_t)dtl_call_data(call);
    return goHelper((uintptr_t)data, run, call, (dtl_value **)args, count);
}
static void free_handle(void *data) { goFree((uintptr_t)data); }

bool bridge_register(dtl_engine *engine, const char *name, size_t length, dtl_kind kind,
                     uintptr_t handle) {
    return dtl_engine_register(engine, name, length, kind, call_helper, (void *)handle,
                               free_handle);
}

void bridge_set_data(dtl_options *options, uintptr_t handle) {
    dtl_options_set_data(options, (void *)handle);
}

static void debug(void *data, const char *label, size_t length, const dtl_value *value) {
    goDebug((uintptr_t)data, (char *)label, length, (dtl_value *)value);
}
void bridge_set_debug(dtl_options *options, uintptr_t handle) {
    dtl_options_set_debug(options, debug, (void *)handle);
}

static void warn(void *data, const char *advice, size_t length) {
    goWarn((uintptr_t)data, (char *)advice, length);
}
void bridge_set_warn(dtl_options *options, uintptr_t handle) {
    dtl_options_set_warn(options, warn, (void *)handle);
}

static int64_t tell_time(void *data) { return goClock((uintptr_t)data); }
void bridge_set_clock(dtl_options *options, uintptr_t handle) {
    dtl_options_set_clock(options, tell_time, (void *)handle);
}

static void fill_random(void *data, uint8_t *buffer, size_t length) {
    goRandom((uintptr_t)data, buffer, length);
}
void bridge_set_random(dtl_options *options, uintptr_t handle) {
    dtl_options_set_random(options, fill_random, (void *)handle);
}

static dtl_value *read_path(void *data, dtl_read *question, const dtl_step *path, size_t count) {
    return goRead((uintptr_t)data, question, (dtl_step *)path, count);
}
static dtl_value *read_keys(void *data, dtl_read *question, const dtl_step *path, size_t count) {
    return goKeys((uintptr_t)data, question, (dtl_step *)path, count);
}
dtl_value *bridge_apply_host(const dtl_engine *engine, uintptr_t handle,
                             const dtl_value *transforms, const char *name, size_t name_length,
                             const dtl_options *options, dtl_error **error) {
    return dtl_apply_host(engine, read_path, read_keys, (void *)handle, transforms, name,
                          name_length, options, error);
}
