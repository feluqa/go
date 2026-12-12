// Copyright (c) Filament
// SPDX-License-Identifier: MIT
// Source: filamentphp/filament d05bafa, ui/core/object.ts.

/** Reads a dictionary's own value, treating inherited names as absent. */
export function ownValue<Value>(
    values: Record<string, Value>,
    name: string,
): Value | undefined {
    return Object.hasOwn(values, name) ? values[name] : undefined
}
