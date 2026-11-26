// Unsigned integers of fixed size.
typedef unsigned char      u8;
typedef unsigned short int u16;
typedef unsigned int       u32;
typedef unsigned long int  u64;
typedef __uint128_t        u128;

static_assert(sizeof(u8)  == 1);
static_assert(sizeof(u16) == 2);
static_assert(sizeof(u32) == 4);
static_assert(sizeof(u64) == 8);

// Signed integers of fixed size.
typedef signed char      s8;
typedef signed short int s16;
typedef signed int       s32;
typedef signed long int  s64;
typedef __int128_t       s128;

static_assert(sizeof(s8)  == 1);
static_assert(sizeof(s16) == 2);
static_assert(sizeof(s32) == 4);
static_assert(sizeof(s64) == 8);

// Target architecture dependant integer types.
typedef u64 uint;
typedef s64 sint;
typedef s64 ku_int;

static_assert(sizeof(uint)   == sizeof(void*));
static_assert(sizeof(sint)   == sizeof(void*));
static_assert(sizeof(ku_int) == sizeof(void*));

typedef float      f32;
typedef double     f64;
typedef __float128 f128;

static_assert(sizeof(f32) == 4);
static_assert(sizeof(f64) == 8);

// This should only be used with pointer types.
#define nil 0

// Do a typecast.
#define cast(T, x) (T)(x)

// Span of raw bytes or string with known byte length.
//
// May also be a string that contains C string pointer
// with known byte length attached to it.
typedef struct {
    // Array pointer to raw bytes.
    u8* ptr;

    // Number of bytes available in {ptr}.
    ku_int num;
} s_u8, str, c_string;

// Simple bootstrap print to stdout.
static void
print(str);

static s_u8
make_span_u8(u8* ptr, ku_int num) {
    str s = {};
    if (num <= 0) {
        return s;
    }

    s.ptr = ptr;
    s.num = num;
    return s;
}

// construct a runtime string from its bytes array pointer and number of bytes
static str
make_str(u8* ptr, ku_int num) {
    return make_span_u8(ptr, num);
}

static void
unsafe_copy(u8* d, u8* s, ku_int n) {
    if (n <= 0) {
        return;
    }

    for (ku_int i = 0; i < n; i += 1) {
        d[i] = s[i];
    }
}

static ku_int
unsafe_get_c_string_byte_length(u8* ptr) {
	ku_int i = 0;
	while (ptr[i] != 0) {
		i += 1;
	}
	return i;
}

static c_string
unsafe_make_c_string_from_ptr(u8* ptr) {
	ku_int num = unsafe_get_c_string_byte_length(ptr);
	c_string s = {};
	s.ptr = ptr;
	s.num = num;
	return s;
}

// Span of strings.
typedef struct {
    // Array pointer to span strings.
    str* ptr;

    // Number of elements available in span.
    ku_int num;
} s_str;

static s_str
make_span_str(str* ptr, ku_int num) {
    s_str s = {};
    if (num <= 0) {
        return s;
    }

    s.ptr = ptr;
    s.num = num;
    return s;
}

static ku_int
copy_u8(s_u8 d, s_u8 s) {
    ku_int n = 0; // number of bytes to copy
    if (d.num > s.num) {
        n = s.num;
    } else {
        n = d.num;
    }
    if (n <= 0) {
        return 0;
    }

    unsafe_copy(d.ptr, s.ptr, n);
    return n;
}

static ku_int
rev_copy_u8(s_u8 d, s_u8 s) {
    ku_int n = 0; // number of bytes to copy
    if (d.num > s.num) {
        n = s.num;
    } else {
        n = d.num;
    }
    if (n <= 0) {
        return 0;
    }

    ku_int i = 0;
    while (i < n) {
        d.ptr[n - 1 - i] = s.ptr[i];
        i += 1;
    }
    return n;
}
