# Copyright (c) 2026 Tiago Vilas Boas.
# SPDX-License-Identifier: Apache-2.0
# Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai
"""Deterministic RNG for task generators.

SplitMix64 over integers only: the sequence is the same on every OS, CPU and
Python version, unlike random.Random helpers whose algorithms may change.
Generators must draw every random choice from here, never from random, time,
hash() or set/dict iteration order of unsorted input.
"""

import hashlib

_MASK = (1 << 64) - 1


def _seed_from(seed: int, labels: tuple) -> int:
    if not isinstance(seed, int) or isinstance(seed, bool) or seed < 0:
        raise ValueError("seed must be a non-negative int")
    material = str(seed) + "".join("\0" + str(label) for label in labels)
    return int.from_bytes(hashlib.sha256(material.encode("utf-8")).digest()[:8], "big")


class Rng:
    """Rng(seed, *labels): labels give independent streams from one seed."""

    def __init__(self, seed: int, *labels: str):
        self._seed = seed
        self._labels = tuple(labels)
        self._state = _seed_from(seed, self._labels)

    def derive(self, *labels: str) -> "Rng":
        """A child stream that does not shift this stream's draws."""
        return Rng(self._seed, *(self._labels + tuple(labels)))

    def next_u64(self) -> int:
        self._state = (self._state + 0x9E3779B97F4A7C15) & _MASK
        z = self._state
        z = ((z ^ (z >> 30)) * 0xBF58476D1CE4E5B9) & _MASK
        z = ((z ^ (z >> 27)) * 0x94D049BB133111EB) & _MASK
        return z ^ (z >> 31)

    def randbelow(self, n: int) -> int:
        """Uniform int in [0, n), by rejection (no modulo bias)."""
        if n <= 0:
            raise ValueError("n must be positive")
        limit = (1 << 64) - ((1 << 64) % n)
        while True:
            x = self.next_u64()
            if x < limit:
                return x % n

    def randint(self, lo: int, hi: int) -> int:
        """Uniform int in [lo, hi], both ends included."""
        if hi < lo:
            raise ValueError("hi < lo")
        return lo + self.randbelow(hi - lo + 1)

    def choice(self, seq):
        if not seq:
            raise ValueError("empty sequence")
        return seq[self.randbelow(len(seq))]

    def shuffle(self, items: list) -> None:
        """Fisher-Yates in place."""
        for i in range(len(items) - 1, 0, -1):
            j = self.randbelow(i + 1)
            items[i], items[j] = items[j], items[i]

    def sample(self, seq, k: int) -> list:
        """k distinct elements, in draw order."""
        pool = list(seq)
        if not 0 <= k <= len(pool):
            raise ValueError("k out of range")
        self.shuffle(pool)
        return pool[:k]

    def token(self, nbytes: int = 8) -> str:
        """Lower-case hex string of nbytes random bytes (ids, fake hashes)."""
        words = [self.next_u64().to_bytes(8, "big") for _ in range((nbytes + 7) // 8)]
        return b"".join(words)[:nbytes].hex()
