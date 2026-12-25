# Copyright 2026 Zyvor AI Labs · https://zyvor.dev
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
"""Public API of the transiva package."""

import ast
from pathlib import Path

import transiva

EXAMPLES = Path(__file__).resolve().parent.parent / "examples"


def test_all_names_resolve():
    missing = [name for name in transiva.__all__ if not hasattr(transiva, name)]
    assert missing == []


def test_hypersdk_names_are_gone():
    for module in (transiva, transiva.client, transiva.exceptions):
        assert [name for name in dir(module) if "HyperSDK" in name] == []


def test_examples_import_existing_names():
    for path in EXAMPLES.glob("*.py"):
        for node in ast.walk(ast.parse(path.read_text(encoding="utf-8"))):
            if isinstance(node, ast.ImportFrom) and node.module == "transiva":
                for alias in node.names:
                    assert hasattr(transiva, alias.name), (path.name, alias.name)
