/* DTL, the Data Transformation Language.
 *
 * Ownership
 *   Everything these functions return as a pointer to an opaque type belongs to
 *   the caller, who frees it with the matching _free function. An argument is
 *   only borrowed, except where a comment says "takes".
 *   Every _free function accepts NULL.
 *
 * Text
 *   Text is UTF-8 and comes with a length in bytes. It does not end in a zero.
 *   A pointer into a value or an error is valid until that value or error is
 *   freed.
 *
 * Threads
 *   One engine can run transforms on many threads at once, once it is set up.
 *   Do not register helpers or change settings while it is in use. A value can
 *   be read by many threads, but built by only one.
 *   Each call to dtl_apply() does its work, and calls your functions, on the thread
 *   that called it. With the setting DTL_THREADS, DTL uses more threads for long
 *   lists. It can then call your functions on several threads at the same time, and
 *   on threads that you did not make. The result is the same.
 */
#ifndef DTL_H
#define DTL_H

/* The version of this header. Versions with the same first number work together,
 * and a higher second number only adds things. */
#define DTL_VERSION_MAJOR 7
#define DTL_VERSION_MINOR 0
#define DTL_VERSION_PATCH 0
#define DTL_VERSION "7.0.0"

#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>

#ifdef __cplusplus
extern "C" {
#endif

typedef struct dtl_engine dtl_engine;
typedef struct dtl_options dtl_options;
typedef struct dtl_value dtl_value;
typedef struct dtl_error dtl_error;
typedef struct dtl_call dtl_call;
typedef struct dtl_read dtl_read;

/* The version of the library, such as "7.0.0". This text does end in a zero, and is
 * never freed. */
const char *dtl_version(void);

/* ---- Values ---- */

typedef enum {
    DTL_UNDEFINED = 0,
    DTL_NULL = 1,
    DTL_BOOLEAN = 2,
    DTL_NUMBER = 3,
    DTL_TEXT = 4,
    DTL_BYTES = 5,
    DTL_ARRAY = 6,
    DTL_OBJECT = 7,
    DTL_REGEX = 8,
    DTL_ANY = 255 /* Only for dtl_engine_register(). */
} dtl_kind;

dtl_value *dtl_undefined(void);
dtl_value *dtl_null(void);
dtl_value *dtl_boolean(bool value);
dtl_value *dtl_number_from_int(int64_t value);
/* Infinity and NaN give undefined. */
dtl_value *dtl_number_from_double(double value);
/* Exact, for numbers that do not fit the types above. Gives undefined if the
 * text is not a number. */
dtl_value *dtl_number_from_text(const char *text, size_t length);
/* Gives NULL if the text is not UTF-8. */
dtl_value *dtl_text(const char *text, size_t length);
dtl_value *dtl_bytes(const uint8_t *bytes, size_t length);

dtl_value *dtl_array(void);
/* Takes the item, even on failure. Fails if `array` is not an array, or if data
 * would be nested more than 500 levels deep. */
bool dtl_array_push(dtl_value *array, dtl_value *item);

dtl_value *dtl_object(void);
/* Takes the value, even on failure. Replaces a field of the same name. Fails as
 * dtl_array_push() does, or if the key is not UTF-8. */
bool dtl_object_set(dtl_value *object, const char *key, size_t key_length, dtl_value *value);

/* Reads JSON. Gives NULL, and an error if `error` is not NULL, if it is
 * malformed. */
dtl_value *dtl_from_json(const char *json, size_t length, dtl_error **error);
/* Writes JSON, as a text value. Bytes become base64. Gives undefined for
 * undefined, which JSON does not have. */
dtl_value *dtl_to_json(const dtl_value *value);

/* Another reference to the same value. This is cheap, whatever its size. */
dtl_value *dtl_value_copy(const dtl_value *value);
void dtl_value_free(dtl_value *value);

/* NULL reads as undefined everywhere. */
dtl_kind dtl_value_kind(const dtl_value *value);
/* False if the value is not a boolean. */
bool dtl_value_boolean(const dtl_value *value);
/* False if the value is not a whole number that fits. */
bool dtl_value_int(const dtl_value *value, int64_t *result);
/* The nearest double. False if the value is not a number. */
bool dtl_value_double(const dtl_value *value, double *result);
/* A number in full, as a text value. Undefined if it is not a number. */
dtl_value *dtl_value_number_text(const dtl_value *value);
/* The contents of text or bytes. NULL, with a length of 0, for anything else. */
const char *dtl_value_text(const dtl_value *value, size_t *length);
const uint8_t *dtl_value_bytes(const dtl_value *value, size_t *length);
/* The number of items or fields. 0 for anything else. */
size_t dtl_value_length(const dtl_value *value);
/* An item of an array. Undefined if there is none. */
dtl_value *dtl_array_get(const dtl_value *array, size_t index);
/* A field of an object, by name. Undefined if there is none. */
dtl_value *dtl_object_get(const dtl_value *object, const char *key, size_t key_length);
/* A field of an object, by position. False if there is none. */
bool dtl_object_entry(const dtl_value *object, size_t index, dtl_value **key, dtl_value **value);

/* ---- Errors ---- */

typedef enum {
    DTL_ERROR_ARGUMENT = 1,      /* This interface was used wrongly. */
    DTL_ERROR_INTERNAL = 2,      /* A bug in DTL. */
    DTL_ERROR_JSON = 3,
    DTL_ERROR_PARSE = 10,        /* A malformed expression. */
    DTL_ERROR_REGEX = 11,        /* A malformed regex. */
    DTL_ERROR_UNKNOWN_HELPER = 12,
    DTL_ERROR_HELPER = 13,       /* A client helper failed. */
    DTL_ERROR_TIMEZONE = 14,     /* The host chose an unknown time zone. */
    DTL_ERROR_HOST = 15,         /* The host could not read some input. */
    DTL_ERROR_TIME_LIMIT = 20,
    DTL_ERROR_REGEX_TIME_LIMIT = 21,
    DTL_ERROR_REGEX_FAILED = 22, /* PCRE2 gave up, for example over memory. */
    DTL_ERROR_TOO_DEEP = 23,
    DTL_ERROR_TOO_LARGE = 24,
    DTL_ERROR_STOPPED = 25,      /* dtl_options_stop() was called. */
    DTL_ERROR_TETCHY = 30        /* Tetchy mode refused something. */
} dtl_error_code;

dtl_error_code dtl_error_get_code(const dtl_error *error);
const char *dtl_error_message(const dtl_error *error, size_t *length);
void dtl_error_free(dtl_error *error);

/* ---- Settings ---- */

typedef enum {
    DTL_TETCHY = 1,              /* 0 or 1; 0 by default */
    DTL_DEPTH = 2,               /* 50 by default */
    /* For these, 0 means no limit. */
    DTL_TIME_LIMIT_MS = 3,       /* none by default */
    DTL_REGEX_TIME_LIMIT_MS = 4, /* for one match; 100 by default */
    DTL_MAX_VALUE_SIZE = 5,      /* in bytes; 50 million by default */
    DTL_MAX_TOTAL_SIZE = 6,      /* in bytes; 250 million by default */
    /* How much to remember of input that stays with the host, in bytes. 16
     * million by default, and 0 remembers nothing. */
    DTL_HOST_CACHE_SIZE = 7,
    /* How many threads the engine can use, together with those that call it. 1 by
     * default, which adds none. More than 1 divides the lists that map(), grep(),
     * group() and sort_by() get, if they are longer than DTL_BATCH_SIZE. See Threads,
     * at the start, for what that asks of your functions. */
    DTL_THREADS = 8,
    /* How many items a thread does at a time. 1000 by default. */
    DTL_BATCH_SIZE = 9
} dtl_setting;

/* ---- Engine ---- */

dtl_engine *dtl_engine_new(void);
void dtl_engine_free(dtl_engine *engine);
/* False if there is no such setting. */
bool dtl_engine_set(dtl_engine *engine, dtl_setting setting, uint64_t value);
/* The default time zone, such as America/Denver. Without this it is the
 * server's. Gives NULL if it worked, or an error if the zone is unknown. */
dtl_error *dtl_engine_set_timezone(dtl_engine *engine, const char *name, size_t length);

/* What to use for one run instead of the engine's settings. */
dtl_options *dtl_options_new(const dtl_engine *engine);
void dtl_options_free(dtl_options *options);
bool dtl_options_set(dtl_options *options, dtl_setting setting, uint64_t value);
/* False if the name is not UTF-8. An unknown zone is reported by dtl_apply(). */
bool dtl_options_set_timezone(dtl_options *options, const char *name, size_t length);
/* Stops the runs that use these options, now and later, with DTL_ERROR_STOPPED.
 * This is the one function that can be called from another thread while the
 * options are in use. Do not free them before it returns. */
void dtl_options_stop(const dtl_options *options);
/* Something of the host's for its helpers, which dtl_call_data() gives them. */
void dtl_options_set_data(dtl_options *options, void *data);
/* Receives what a transform gives to debug(). The label and value are borrowed. */
void dtl_options_set_debug(dtl_options *options,
                           void (*debug)(void *data, const char *label, size_t label_length,
                                         const dtl_value *value),
                           void *data);
/* Receives advice about a transform from dtl-core. It has the expression in it.
 * An engine gives each advice once. The text is borrowed. Without this, there is
 * no advice. */
void dtl_options_set_warn(dtl_options *options,
                          void (*warn)(void *data, const char *advice, size_t length),
                          void *data);
/* Gives the time in milliseconds since 1970, instead of the system clock. */
void dtl_options_set_clock(dtl_options *options, int64_t (*clock)(void *data), void *data);
/* Fills a buffer with random bytes, instead of the system. */
void dtl_options_set_random(dtl_options *options,
                            void (*random)(void *data, uint8_t *buffer, size_t length),
                            void *data);

/* Runs a transform.
 *
 * `transforms` is one expression, one transform, or an object of named
 * transforms that starts at "out". `name` starts somewhere else, and can be
 * NULL. `options` can be NULL.
 *
 * Gives NULL, and an error if `error` is not NULL, if something stops it. */
dtl_value *dtl_apply(const dtl_engine *engine, const dtl_value *input, const dtl_value *transforms,
                     const char *name, size_t name_length, const dtl_options *options,
                     dtl_error **error);

/* ---- Input that stays with the host ----
 *
 * dtl_apply_host() runs a transform on data that is not copied in first. It asks
 * for each part when it needs it, so it suits large data of which little is
 * used. The result is a complete copy, the same as dtl_apply() gives.
 *
 * The data must not change during the call. The functions are only called during
 * it, on the same thread unless you set DTL_THREADS. The same data can be asked for
 * more than once. */

/* A step into the data: a key of an object, or if `key` is NULL a position in
 * an array. */
typedef struct {
    const char *key;
    size_t key_length;
    size_t index;
} dtl_step;

/* Answers a question about the data at a path. No steps means the input itself.
 * There are four ways to answer:
 *
 *   - return a value, or NULL if there is nothing there
 *   - call dtl_read_array() or dtl_read_object(), and return NULL: DTL will ask
 *     for what is inside as it needs it
 *   - return a whole array or object as a value: then nothing inside it is asked
 *     for, which is faster if it is small, such as one record
 *   - call dtl_read_fail(), and return NULL: the transform stops with an error */
typedef dtl_value *(*dtl_host_function)(void *data, dtl_read *question, const dtl_step *path,
                                        size_t count);

void dtl_read_array(dtl_read *question, size_t length);
void dtl_read_object(dtl_read *question);
void dtl_read_fail(dtl_read *question, const char *message, size_t length);

/* `read` answers as above. `keys` returns the keys of an object that was left
 * with the host, as an array of text, in order. `data` is passed to both. The
 * rest is as for dtl_apply(). */
dtl_value *dtl_apply_host(const dtl_engine *engine, dtl_host_function read, dtl_host_function keys,
                          void *data, const dtl_value *transforms, const char *name,
                          size_t name_length, const dtl_options *options, dtl_error **error);

/* Checks a stored transform without running it. Gives an object with three
 * lists: "errors", which make it invalid, "warnings" and "helpers". */
dtl_value *dtl_validate(const dtl_engine *engine, const dtl_value *transform);

/* ---- Client helpers ---- */

/* A helper gets its arguments, which are borrowed, and returns a new value.
 * There is at least one, which is undefined if the expression gave none.
 * NULL means undefined. To fail, call dtl_call_fail() and return NULL.
 * It can be called from many threads at once. */
typedef dtl_value *(*dtl_helper)(void *data, dtl_call *call, const dtl_value *const *args,
                                 size_t count);

/* Registers a function for one kind of first argument, or DTL_ANY. Null counts as
 * DTL_UNDEFINED here. Call this
 * again with the same name to add another kind. Registering a kind that the
 * helper already has replaces it, for built-in helpers too.
 *
 * `free_data`, if not NULL, is called with `data` when it is no longer needed.
 * False if the name or the kind is not valid; `data` is then not freed. */
bool dtl_engine_register(dtl_engine *engine, const char *name, size_t length, dtl_kind kind,
                         dtl_helper helper, void *data, void (*free_data)(void *data));

/* What dtl_options_set_data() was given for this run, or NULL. */
void *dtl_call_data(const dtl_call *call);
/* Stops the transform, with an error that names the helper. */
void dtl_call_fail(dtl_call *call, const char *message, size_t length);
/* Runs a transform that was given to the helper, as map() does: expression text
 * or the name of another transform. Gives NULL if it fails; the helper should
 * then return NULL, and the error is passed on. */
dtl_value *dtl_call_transform(dtl_call *call, const dtl_value *input, const dtl_value *transform);

#ifdef __cplusplus
}
#endif

#endif
