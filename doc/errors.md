I am designing a statically typed systems programming language. I would like to discuss and explore error handling. My language has multiple return values and I want to treat errors as values somewhat similar to Go, but better. There is no hidden control flow in the language, like exceptions or destructors. It does have interfaces that work similar to Go's interfaces.

========================

# Error Handling Design for a Statically Typed Systems Language

Given your constraints (multiple return values, errors-as-values, no hidden control flow, Go-like interfaces, no destructors), here's a structured exploration of the design space.

## The Core Tension

Go's `(T, error)` pattern has known weaknesses:

1. **The zero-value trap**: `if err != nil` is easy to forget; the compiler doesn't help.
2. **Error loss on wrapping**: `fmt.Errorf("...: %w", err)` is stringly-typed and allocates.
3. **No exhaustiveness**: nothing forces you to handle *which* error.
4. **Silent ignoring**: `result, _ := f()` compiles fine.
5. **Error types are ad-hoc**: `error` is an interface with one method; classification is dynamic.

Since you have multiple return values and no destructors, you have more design freedom than Go did in 2007.

## Option A: Sum Types as Return Values (Rust/Swift-like, but multi-return)

Instead of `(T, error)`, return a single sum type `Result[T, E]`. But you said errors-as-values "somewhat similar to Go" — so maybe keep multiple returns but make the error position *typed*:

```rust
fn read(path: Path) -> (data: Bytes, err: IOError | PermissionError | NotFound)
```

The second return value is a **typed error set** (like Zig's error sets, or Swift's typed throws). Callers must handle the set or propagate it. This gives you:

- Static exhaustiveness over error kinds
- No allocation for error identity
- `err == nil` becomes a check against a known enum-ish type

**Open question**: do you make the error position implicitly nilable, or does the caller always get an `Option[ErrSet]`?

## Option B: Must-Use Enforcement

If the error is a distinct return position, the compiler can require the caller to *do something* with it before using the success value. This is the "better than Go" lever:

```rust
let (data, err) = read(path);
// Using `data` here is a compile error until `err` is matched or explicitly discarded
match err {
    None => use(data),
    Some(e) => return e,
}
```

The key design choice: **can you use the `T` before handling the error?** In Go you can (and bugs ensue). If you tie the success value's *typestate* to the error having been consumed, you get linear-types-flavored safety without hidden control flow.

This is essentially: the tuple is a product of `Option[T]` and `ErrSet`, and the type system tracks that you can't project the `T` out until the `ErrSet` is known-empty.

## Option C: Error Sets + Interfaces

You mentioned Go-style interfaces. A natural fit:

- Errors are concrete structs implementing an `Error` interface (message, maybe category).
- The *return position type* is a **closed error set** (enum of concrete error types), which is more precise than `error`.
- Widening to `error` / `any` is explicit (an upcast), so you retain precision where you want it and erase where you don't.

This gives you Go's flexibility (any type can be an error) with static knowledge of *which* errors a function can produce. Zig and Swift's typed throws are the reference points.

## Option D: Propagation Sugar Without Hidden Control Flow

Your "no hidden control flow" rule doesn't forbid an explicit `try`/`?` operator — it forbids *implicit* unwinding. So:

```rust
let data = try read(path);   // expands to: match err { None => data, Some(e) => return e }
```

This is visible at the call site, deterministic, and composes. The question is whether `try` can only appear in functions whose signature declares a compatible error set. If yes, you get checked propagation (like Java's `throws` but for values). If no, you get Rust's ergonomics without the signature noise.

**Design question**: do you want *error set inference* (function's error set is inferred from its body and its callees, à la Zig) or *explicit declaration*? Inference is ergonomic but creates fragile signatures under refactoring.

## Cross-Cutting Questions to Resolve

1. **Nil vs. Option**: Is the "no error" case a zero value (Go-style, `nil`) or an `Option[Err]`? Zero-value is ergonomic but reintroduces the nil-trap unless the must-use rule catches it.

2. **Error identity**: Are error values comparable by identity, by value, or by tag? For exhaustiveness, a tag/enum discriminant is nearly required.

3. **Wrapping/context**: Without destructors and with no hidden control flow, error wrapping must be explicit. Consider a first-class `Context(err, message, span)` that *preserves* the original error's tag so exhaustiveness still works after wrapping. This is where Go's `%w` fails and you can improve.

4. **Defer/cleanup**: You have no destructors. How does cleanup interact with early error returns? Either explicit `defer`-like blocks (visible, fine) or scope-exit values. Since errors-as-values means every `try` is a `return`, cleanup must be explicit — worth stating as a language invariant.

5. **Interfaces + errors**: If `error` is an interface, a value of interface type loses its concrete error set. Decide whether `error`-typed values are "opaque" (can't exhaustively match) and whether you offer a downcast with a failure branch.

6. **Multi-return + error in non-last position**: Go convention puts error last. With named multiple returns you could enforce "at most one error-typed return, and it's a designated slot" — giving the compiler a hook for must-use and `try`.

## A Concrete Sketch

```
type IOError = enum { NotFound, PermissionDenied, Closed }
type ParseError = enum { BadSyntax(pos), Overflow }

fn read_config(path: Path) -> (Config, IOError | ParseError) {
    let (text, e1) = try read(path);        // e1: IOError
    let (cfg,  e2) = try parse(text);       // e2: ParseError
    return (cfg, none);
}

// Caller:
let (cfg, e) = read_config(p);
match e {
    none        => run(cfg),
    IOError.NotFound => create_default(),
    IOError.*   => log_and_exit(e),         // wildcard within a set
    ParseError.BadSyntax(pos) => report(pos),
    ParseError.Overflow => ...,
}
```

Here: error sets are closed and exhaustive-matchable; `try` is visible sugar; `none` is explicit; the success value is only usable after `e` is matched (must-use). No hidden control flow, no allocation, Go-like interfaces still available for dynamic cases.

## What "Better Than Go" Should Mean

I'd argue the concrete wins to target are:

- **Typed error sets** (exhaustiveness, precision) instead of bare `error`.
- **Must-use / typestate** so the success value can't be used before the error is handled.
- **Structure-preserving wrapping** so context doesn't destroy matchability.
- **Visible propagation** (`try`) that's checked against the declared error set.

The main costs to weigh: error set inference fragility, verbosity of exhaustive matches (mitigate with wildcards/scoping), and the interaction between interface erasure and exhaustiveness.

Which of these threads do you want to dig into? The must-use/typestate mechanism and the wrapping-preserves-tag design are probably the two highest-leverage places to get "better than Go" without violating your no-hidden-control-flow rule.

==============================

I am thinking about introducing two error types. Error interface which can hold dynamic types of errors and carry more information and integer-like error type for low-level code where allocations are problematic or not wanted. One of my concerns is naming errors in code. For my integer errors I am thinking of introducing some compiler magic macro that takes any readable identifier-like name and turning it into integer, that way there is no need to declare all possible values upfront, programmer can introduce them as code develops naturally. However there are of course issues with this approach. How compiler be sure that programmer has not made a typo in error name and thus introduced totally new error number, instead of the one he actually wanted

===========================

# Two-Tier Errors and the Typo Problem

Your split is a good one — it mirrors the real distinction between *control-flow-relevant error identity* (hot paths, must be allocation-free and comparable) and *diagnostic detail* (cold paths, can allocate and carry context). Let me dig into the integer tier and the typo problem, since that's where the interesting design tension lives.

## Framing the Typo Problem

Your "name → number" macro is essentially **implicit declaration by use**. The failure mode is: a typo silently *introduces* a new error rather than *referring* to an existing one. Note this is exactly the failure mode of stringly-typed errors, just compressed into an integer. The core issue is that the set of valid names is **open** — nothing closes it, so the compiler has no basis to reject an unknown name.

You cannot get typo-safety from an open namespace. Every solution is some way of making the namespace **closed**, or **checkable against a closed artifact**, while keeping declaration cheap. Here are the viable strategies, roughly ordered by how much they preserve your "introduce names as code develops naturally" goal.

## Strategy 1: Scope Closure via `error` Blocks (Zig-like, but scoped)

Instead of free-floating magic names, require the set to be *declared in one place* but keep the syntax cheap:

```
error IO {
    NotFound
    PermissionDenied
    Closed
}

// or, single-line:
error IO { NotFound, PermissionDenied, Closed }
```

The macro-like reference is then `IO.NotFound`, and `IO.NotFound` is **checked against the block**. Typos are compile errors because the namespace is closed by the block. This is basically Zig's `error{...}` sets — and it's the most direct answer: you get declaration-as-you-develop (you edit one block), and typo safety for free.

**Trade-off**: it's *not* fully implicit. You maintain a block. But this is the minimum viable closure and it's what Zig converged on after considering your exact problem.

## Strategy 2: Implicit Introduction with a Compile-Time "First Use Wins" Registry

Keep the magic name syntax, but have the compiler *intern* names into a per-module (or per-crate) registry at first use, and **warn/error on names that appear only once** or that are "suspiciously close" (edit distance) to an interned name.

```
let e = err(NotFound);      // interns "NotFound" -> 1
let f = err(NotFoud);       // NEW: warns "did you mean NotFound? (edit distance 1)"
```

- On *first* use anywhere, a name is legitimately new — no error.
- The real protection is **use-count / near-miss analysis**: a name used exactly once, or within edit distance 1–2 of an interned name, is flagged. That catches the typo *and* the "typo introduced a new error, then both are used" case.
- A build artifact (the interned registry, checked into VCS or emitted as a sidecar) makes this **cross-build stable** and diffable in review.

This is the closest to your original vision. It's a linter-grade guarantee (warning), not a type-system guarantee, unless you promote near-miss to an error and require an explicit `err!` / `err_new` marker to introduce a genuinely new name. That's a nice dial: `err(Foo)` only *refers*, `err_new(Foo)` *declares*. Then typos using `err(...)` become hard errors.

**This is probably my favorite for your constraints**, because it preserves natural development and gets you real safety with one explicit bit (`new` vs. not) at introduction sites.

## Strategy 3: Closed by Default, Explicit Widening

Make `err(Name)` only valid for names **already declared in the current error set** (declared via a `returns ErrSet` on the function, or an `error{}` block). Genuinely new errors must be added to the set — one line — and the compiler checks every `err(Name)` against it. This is Strategy 1 with the block living on the function signature instead of a top-level block.

## Strategy 4: Hash the Name, Keep the String in Debug Builds

You want integers but names in code. Compute a stable hash of the identifier → integer, but **also** embed the string in debug metadata so diagnostics, logs, and exhaustive-match messages are readable. This doesn't solve typos by itself, but it lets you layer Strategy 2's near-miss detection on *the string form* (you always have it), and it makes the integer errors debuggable. Also decide a collision policy (e.g., on collision, fall back to a stable interning order rather than pure hash).

Important sub-decision: **stability of the number**. If the integer is derived from interning order, it changes as you add errors — bad for wire protocols / ABI / logs across versions. If it's derived from the name hash, it's stable but collision-prone. Consider: name-hash for *identity in-memory*, but a separate explicit `code(...)` mapping when values cross a boundary. Systems languages usually need both.

## Strategy 5: Scope-Local Intern as the Safety Net

Because you have no hidden control flow and errors are values, you can make interning **lexically scoped** rather than global:

- Within a function or module, the first `err(Name)` binds `Name` for the rest of that scope, and later uses must match it exactly (checked against the binding, so a *second* spelling in the same scope is caught by ordinary name resolution).
- Across scopes, the registry union at link/check time catches conflicts.

This catches the most common typo (same function, two spellings) using mechanisms you already need for name resolution, without a global closed set.

## The Compiler-Magic Caveat

Two things to nail down before committing to "magic macro":

1. **What is `err(X)` syntactically?** If `X` is a bare identifier token, the compiler is doing name resolution on something that isn't declared — you're inventing a declaration-by-use rule in a statically typed language. That's a real semantic addition, not just sugar. Be explicit in the spec: "an identifier in error position introduces-or-refers." Then all the checks above become natural.

2. **Interaction with the `Error` interface tier.** You want the integer error to be *coercible* to `Error` (to carry detail, cross API boundaries). Decide whether the coercion preserves the integer identity (so you can downcast back and match exhaustively) or erases it. If it erases, your exhaustiveness guarantee stops at the interface boundary — which is fine, but should be a documented invariant.

## Recommended Shape

- **`err(Name)` refers; `err_new(Name)` declares.** Typos use the wrong one or hit a near-miss check.
- **Per-function (or per-scope) closed error sets** give real typo safety; a top-level `error{}` block is the ergonomic bulk form.
- **Name→integer via stable hash, with the string retained in debug metadata** for diagnostics.
- **Near-miss (edit distance) + use-count linter** as the backstop for the "introduced by typo, used exactly once" case, promoting to error when near a declared name.
- **`Error` interface for detail; integer for identity; explicit upcast, documented erase-at-boundary.**

## Questions Worth Answering Next

1. Do you want the integer↔`Error` coercion to be **lossless** (downcastable) or **erasing**? This determines whether exhaustiveness survives API boundaries.
2. Is the integer **name-hash (stable, collision-handled)** or **intern-order (unstable, compact)**? Affects wire/ABI and logging.
3. How much do you trust a **linter** vs. requiring **closed sets**? Strategy 2 is more flexible but is a warning-grade guarantee unless near-miss is promoted to error; Strategy 1 is a type-system guarantee at the cost of a declaration block.

The single highest-leverage decision is probably #3, because it determines whether typo safety is a *guarantee* or a *best-effort*. Which way are you leaning?

=====================

I also want to discuss dynamic allocation of error interfaces. Since my language does not have any advanced memory management like GC or reference counting or move semantic, just plain old manual memory management with some modern conveniences, then there is a question how to allocate errors and how to free them. What language policy should be introduced for that? How this problem is solved by other similar languages, are there experimental approaches worth pursuing? It should be noted that errors are meant to bubble up the call chain and thus cannot be stack allocated

=====================

# Error Interface Allocation Without GC/RC/Move: Policy Options and Prior Art

Your constraint is unusually tight: errors must bubble up the call chain, cannot be stack-allocated, and you have neither GC, refcounting, nor move semantics. This rules out the easy answers (Go's GC handles it; Rust's move/`Box` handles it; C++'s exception machinery handles it via a special mechanism you probably don't want to replicate). You need an explicit ownership policy encoded in the type system or calling convention. Here are the viable designs, the prior art, and the trade-offs.

## What Other Languages Actually Do (and Why It Doesn't Transfer Directly)

**Go**: The `error` interface is two machine words; assigning a non-pointer concrete error *boxes* it to the heap . Go gets away with this because the GC reclaims it. Sentinels (`io.EOF`) are package-level globals allocated once, avoiding per-call allocation . Without GC, you inherit the boxing behavior but not the reclamation.

**Rust**: `Box<dyn Error>` puts the error on the heap with ownership tracked by the type system; `Drop` frees it at scope exit . This relies on move semantics and destructors—both of which you've excluded. Without move, you cannot express "ownership transferred to the caller."

**C++ exceptions**: The exception object is allocated in *unspecified* storage—crucially, **never** by the global allocation functions . The runtime owns it until the last handler exits, then destroys it. This is the closest prior art to what you need: a runtime-managed, non-stack error object. But it's tied to unwinding, which violates your no-hidden-control-flow rule.

**Zig**: Errors are integers (error sets), no allocation at all. Rich context is passed separately via `anyerror` or explicit out-parameters, with allocators threaded explicitly . Zig sidesteps the problem by keeping errors allocation-free and making the *caller* provide an allocator when detail is needed.

The lesson: every language that solves this either has automatic reclamation (GC/RC/destructors), special runtime support (C++), or **avoids allocation entirely for the error identity** (Zig). Your two-tier design already points toward the Zig answer for the integer tier—the hard part is the `Error` interface tier.

## Policy Options for the `Error` Interface Tier

### Option 1: Arena/Region Scoping (Recommended)

Errors allocated during a call chain live in an **arena** whose lifetime is tied to the error-handling scope, not to individual values.

**Policy**: The language provides an `ErrorArena` (or region) that is implicitly available in any function returning an `Error`-typed value. Allocation of a rich error object happens *in the arena of the function that originated it*, and the arena is passed **up** the call chain alongside the error. When the ultimate handler finishes with the error, it explicitly destroys the arena.

This mirrors how error "bubbling" actually works: errors from a deep call site outlive the frame that created them, but only until the top-level handler deals with them. An arena matches that lifetime exactly.

**Prior art**: Zig's allocator-passing discipline  is the moral equivalent—you make the allocation policy explicit and caller-driven. Arena allocators are a standard manual-memory technique; you're just specializing one for the error path.

**Trade-off**: The handler must know to destroy the arena. You can make this ergonomic by having the error-set type carry a destructor-like explicit `close(arena)` call, or by scoping the arena to a `match`/handler block so it's destroyed at block exit—but that reintroduces a form of scope-exit cleanup. Since you forbade destructors, the explicit `close` is the honest answer; the type system can enforce that an `Error` value's arena cannot be used after `close` (linear-ish tracking on the arena token only, which is much simpler than full move semantics).

### Option 2: Caller-Provided Error Buffer (Out-Parameter)

The function that *originates* a rich error writes it into a caller-provided buffer. The buffer lives in the caller's frame (or a caller-owned arena), so lifetime is trivially correct and no allocation occurs on the hot path if the buffer is sized/embedded.

```
fn read(path: Path, err_buf: &mut ErrorBuffer) -> (Config, ErrorRef)
```

**Prior art**: Zig's `Allocator` parameter is the generalized form ; this is the specialized "error allocator." It also resembles how some C APIs take an `errno`-style out-pointer, but with a structured buffer.

**Trade-off**: Every function in the call chain must thread the buffer, which is verbose and couples signatures. Mitigate by making `ErrorBuffer` part of an implicit "error context" that's only *required* when the function can originate (not merely propagate) rich errors. Propagation of an already-allocated error just passes the pointer.

### Option 3: Two-Phase Error (Integer First, Detail on Demand)

The hot path returns only the integer error. If the handler wants detail, it calls a separate function that reconstructs or fetches the rich error, allocating at *that* point (in the handler's arena).

**Prior art**: This is close to how `errno` works in C (integer set, detail via `strerror`), but modernized: the integer carries identity, and a registry maps it to static metadata (message template, category) without allocation. Dynamic detail (source location, contextual values) is captured only when explicitly requested.

**Trade-off**: You lose automatic context propagation. The error's "story" (which call site, what path) must be explicitly threaded or reconstructed. But for many systems contexts, static metadata + a span/position is enough, and this keeps the hot path allocation-free entirely.

### Option 4: Sentinel + Static Pool for Common Errors

Pre-allocate a fixed pool of error structs at program init (or per-thread), and errors from the pool are handed out with a **generation counter**. The pool never frees—it cycles. This is a form of "error object reuse" without refcounting.

**Prior art**: Go's sentinels are the degenerate case (one instance, never freed) . A pool generalizes this to a bounded set of dynamic errors.

**Trade-off**: Bounded capacity; an error chain deeper than the pool size must fall back to dropping context or blocking. Generation counters prevent use-after-reuse but add a word to every error reference. Suitable only if you can bound concurrent in-flight errors.

## The Core Policy Question: Who Owns the Error?

Regardless of mechanism, your language needs a stated **ownership rule**. The cleanest one for your constraints:

> **The error's memory is owned by the handler that ultimately consumes it, and the allocation mechanism is determined at the origin site and carried with the error.**

This means the `Error` interface value must carry not just a vtable/type tag but also a **deallocation strategy tag** (arena pointer + offset, pool ID + generation, static sentinel = no-op, etc.). This is essentially a manual, explicit version of what C++'s exception runtime does implicitly , or what a custom allocator-aware `Box` would do in Rust if move semantics were replaced by an explicit "consume" operation.

The cost: your `Error` interface is wider than Go's two words—it needs at minimum a type tag, a data pointer, and a deallocation descriptor. That's acceptable for the cold path; the integer tier remains one word.

## What I'd Recommend

Given your constraints, **Option 1 (arena) as the primary policy, with Option 3 (integer-first, detail-on-demand) as the fast path**, and **Option 2 (caller buffer) as the escape hatch for allocation-sensitive callers**.

Concretely:

1. **Integer errors carry identity and control flow.** No allocation, exhaustively matchable, typo-checked via your previous design.
2. **Rich `Error` values are allocated in a per-handling-scope arena.** The arena token is threaded through the error return (as part of the error-set type, not as a separate return value—your multiple-return design can put it in a hidden companion slot that's only materialized when an `Error` is constructed).
3. **The handler explicitly `close`s the arena** after matching on the error. The type system enforces that the error value is not used after close (a linear constraint on the arena token only, not on the error data).
4. **Callers that cannot afford even arena allocation** opt into the caller-buffer form, which the compiler can specialize or monomorphize (since you have static typing, the buffer size is known at the call site).

## Questions to Resolve

1. **Is the arena implicit or explicit?** Implicit (compiler threads it) is ergonomic but edges toward hidden machinery; explicit (a parameter) is honest but verbose. Your no-hidden-control-flow rule suggests explicit, but the "companion slot" idea may thread it without user-visible syntax.
2. **Does propagating an `Error` copy or reference the arena?** If it references, you need a rule preventing the origin arena from closing while a propagated reference exists—this is the one place you might need a lightweight lifetime/borrow check on arena tokens.
3. **Can an `Error` outlive its handling scope?** If yes (e.g., stored in a long-lived structure), the arena model fails; you need explicit "promote to heap" with a corresponding ownership transfer. Decide whether this is allowed at all.
4. **How does the integer error coerce to `Error`?** Static metadata (message template, category) can live in a read-only table indexed by the integer—no allocation, and the arena only holds *dynamic* context. This keeps the common case cheap and makes the arena small.

The arena approach is the only one I know of that gives you **bubbling lifetime without GC, without move, and without hidden control flow**, because the arena's lifetime *is* the error-handling scope, which is already visible in your code as a `match` or handler block. The prior art is mostly in manual-memory systems (arena allocators) and Zig's explicit-allocator discipline ; C++'s exception object storage is the conceptual ancestor , but your version is explicit and value-based rather than unwinding-based.

Which direction fits your mental model better—the implicit companion-slot arena, or the fully explicit caller-buffer threading?

====================

I like idea of specialized pool for errors. Maybe we can combine it with implicit context for functions that need it

====================

Combining a specialized error pool with implicit context for functions that need it is feasible, but the key is to distinguish between "thread-local" and "call-chain propagation." There are two mature approaches in the search results that can serve as direct references: the implicit error trace channel in Zig's compiler, and the thread-local context chain in Boost.LEAF. Both avoid GC and move semantics, relying instead on fixed storage or stack objects.

### Option One: Zig-Style "Implicit Error Trace Parameter" (Recommended)

Zig's approach is very close to your needs. Zig passes a pointer to a `StackTrace` as a "hidden parameter" to **every function that may return an error**, usually kept in a register, with almost zero overhead on the success path. When an error is returned, the function writes the return address to this trace buffer, and as the error propagates upward, the trace is progressively completed. Later improvements made it so that even functions that do not return errors can participate in passing this trace.

Mapped to your language: **you can introduce a "hidden error context pointer" parameter**, but it only appears when the function signature declares that it needs to create a rich error (or explicitly opts in). The error pool is not global TLS, but rather a fixed-size context structure allocated by the top-level handler on the stack (or in a statically reserved area) and passed down the call chain through this hidden parameter. When a function needs to create a rich error, it takes a slot from the context, fills it in, and returns the integer error code. After the integer error bubbles up to the handler, the handler reads the detail slot corresponding to that integer from the context.

Advantages: zero allocation, no reliance on TLS, explicit lifetime (the context lives on the handler's stack). Disadvantages: all intermediate functions must transparently pass this pointer, but this can be handled automatically by the compiler as an ABI convention, not requiring the programmer to write it manually.

### Option Two: LEAF-Style "Stack Error Context Chain + TLS Pointer"

Boost.LEAF's design is: the handler declares a `context<E...>` object on the stack, and a pointer to this context is stored in TLS. When a callee needs to report an error, it finds the current active context through TLS and **stores the error payload directly in the caller's stack object**. If there are multiple contexts on the call chain, they are linked together via pointers.

This is very close to the "error pool + implicit context" you envisioned: the pool is actually a stack object on the handler side, and TLS only holds a lightweight pointer (not the error data itself). When an error occurs, the callee borrows space from the current active context to write the detail. The review noted that this design has "runtime overhead for creating and destroying contexts even on the success path", but the overhead is fixed and small (essentially just TLS read/write plus a few pointer operations).

For your language, you can simplify it as: **the handler declares an `ErrorContext` on the stack, the compiler implicitly saves its address in TLS at the start of the handler scope, and functions that need to create rich errors retrieve it via an intrinsic**. The pool size is determined by the context declaration (for example, `ErrorContext<8>` means it can hold 8 rich errors).

### Specific Suggestions for Combining the Two

If you choose the LEAF path, you can further refine the "pool":

1. **Context is a fixed-size slot array**, for example 8 slots, each slot storing `{integer_error_code, type_tag, payload_bytes}`. The payload size has an upper limit (for example 64 bytes), and large data is handled by the caller through an out-parameter.
2. **TLS only stores the pointer to the current context**, not the error data. Reading TLS is just one instruction (or a stack AND operation) on most platforms, with negligible overhead.
3. **When a function needs to create a rich error**, it checks whether the current context has a free slot. If so, it takes one and writes the integer code and payload. If not, it **silently discards the detail** and returns only the integer code (LEAF behaves this way: "if storage is not available, the error object is discarded"). This ensures that the hot path never fails due to insufficient pool space.
4. **When an error bubbles up to the handler**, the handler looks up the matching slot based on the integer code. Since the slot is in the handler's own stack context, lifetime is naturally correct; the handler does not need to manually "free" it; it is automatically reclaimed when the stack frame is destroyed.

### One Issue to Watch Out For

The LEAF review explicitly pointed out that TLS-based context chains have a potential problem on **coroutines/fibers**: when a coroutine yields and resumes, the TLS pointer may point to the wrong context, or a context on a suspended coroutine may be missed. If your language plans to support coroutines, it is safer to use Zig-style **explicit hidden parameter passing**, because the parameter travels with the call frame and does not depend on TLS.

Therefore: if your language is a single-threaded/synchronous system without coroutines, the LEAF path is more concise. If you need to support coroutines or multi-threading, the Zig hidden parameter path is more robust.

### What Do You Think of This Combined Solution?

You can define it this way: **`ErrorContext` is a stack object declared by the handler, the compiler implicitly passes its address as a hidden parameter to functions that declare `needs_context`, and functions that create rich errors borrow slots from it**. The integer error code remains one word, and the rich detail stays in the stack context of the handler, requiring no heap allocation and no move semantics. The programmer only needs to declare the context once in the handler; intermediate functions are completely unaware of its existence.

Does this match your envisioned "implicit context" form? Or do you prefer a more explicit approach, such as requiring functions to explicitly declare a context parameter, similar to Zig's explicit `Allocator`?
