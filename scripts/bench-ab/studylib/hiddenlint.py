# Copyright (c) 2026 Tiago Vilas Boas.
# SPDX-License-Identifier: Apache-2.0
# Downshift by Tiago Vilas Boas · https://github.com/tiagovilasboas/downshift-ai
"""Lint for hidden Python tests: no callable assigned to a class attribute.

pyrunner snapshots every callable class attribute of the loaded test classes and
rejects a run that changed one, so `cls.op = staticmethod(add)` in setUpClass
would reject a correct solution. This scans for a lambda, or a
staticmethod/classmethod/partial/partialmethod/property call, assigned (plain or
annotated) to `cls.x`, `type(self).x`, `self.__class__.x` or `<ClassName>.x` for a
class defined in the same file, and for `setattr(<those>, name, <callable>)`;
a bare name is not flagged because it is usually data.
"""

import ast
import os

_WRAPPERS = {"staticmethod", "classmethod", "partial", "partialmethod", "property"}
_CLASS_NAMES = {"cls", "klass"}


def _is_class_ref(base, classes) -> bool:
    if isinstance(base, ast.Name):
        return base.id in _CLASS_NAMES or base.id in classes
    if isinstance(base, ast.Attribute):
        return base.attr == "__class__"
    return (isinstance(base, ast.Call) and isinstance(base.func, ast.Name) and base.func.id == "type"
            and len(base.args) == 1)


def _is_class_target(t, classes) -> bool:
    return isinstance(t, ast.Attribute) and _is_class_ref(t.value, classes)


def _is_callable_value(v) -> bool:
    if isinstance(v, ast.Lambda):
        return True
    if isinstance(v, ast.Call):
        f = v.func
        return (isinstance(f, ast.Name) and f.id in _WRAPPERS) or (isinstance(f, ast.Attribute) and f.attr in _WRAPPERS)
    return False


def _flagged(node, classes) -> bool:
    if isinstance(node, (ast.Assign, ast.AnnAssign)):
        targets = node.targets if isinstance(node, ast.Assign) else [node.target]
        return _is_callable_value(node.value) and any(_is_class_target(t, classes) for t in targets)
    if isinstance(node, ast.Call) and isinstance(node.func, ast.Name) and node.func.id == "setattr" and len(node.args) == 3:
        return _is_class_ref(node.args[0], classes) and _is_callable_value(node.args[2])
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
            classes = {n.name for n in ast.walk(tree) if isinstance(n, ast.ClassDef)}
            for node in ast.walk(tree):
                if _flagged(node, classes):
                    found.append(f"{rel}:{node.lineno}")
    return sorted(found)
