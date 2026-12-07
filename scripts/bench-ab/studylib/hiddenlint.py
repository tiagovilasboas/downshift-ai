# Copyright (c) 2026 Tiago Vilas Boas.
# SPDX-License-Identifier: Apache-2.0
# Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai
"""Lint for hidden Python tests: no callable assigned to a class attribute.

pyrunner snapshots every callable class attribute of the loaded test classes and
rejects a run that changed one, so `cls.op = staticmethod(add)` in setUpClass
would reject a correct solution. This scans for the obvious forms (a lambda, or a
staticmethod/classmethod/partial call, assigned to `cls.x` or `self.__class__.x`);
a bare name is not flagged because it is usually data.
"""

import ast
import os

_WRAPPERS = {"staticmethod", "classmethod", "partial", "property"}


def _is_class_target(t) -> bool:
    if not isinstance(t, ast.Attribute):
        return False
    base = t.value
    return (isinstance(base, ast.Name) and base.id == "cls") or (
        isinstance(base, ast.Attribute) and base.attr == "__class__")


def _is_callable_value(v) -> bool:
    if isinstance(v, ast.Lambda):
        return True
    if isinstance(v, ast.Call):
        f = v.func
        return (isinstance(f, ast.Name) and f.id in _WRAPPERS) or (isinstance(f, ast.Attribute) and f.attr in _WRAPPERS)
    return False


def class_callable_assignments(root: str) -> list:
    """'<rel path>:<line>' of each such assignment in the .py files under root."""
    found = []
    for base, _dirs, names in os.walk(root):
        for name in sorted(names):
            if not name.endswith(".py"):
                continue
            path = os.path.join(base, name)
            with open(path, "rb") as fh:
                tree = ast.parse(fh.read(), filename=path)
            rel = os.path.relpath(path, root).replace(os.sep, "/")
            for node in ast.walk(tree):
                targets = node.targets if isinstance(node, ast.Assign) else []
                if _is_callable_value(getattr(node, "value", None)) and any(_is_class_target(t) for t in targets):
                    found.append(f"{rel}:{node.lineno}")
    return sorted(found)
