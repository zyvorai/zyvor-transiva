# Copyright 2026 Zyvor AI Labs · https://zyvor.dev
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
"""Transiva exceptions."""


class TransivaError(Exception):
    """Base exception for all Transiva errors."""
    pass


class AuthenticationError(TransivaError):
    """Authentication failed."""
    pass


class JobNotFoundError(TransivaError):
    """Job not found."""
    pass


class APIError(TransivaError):
    """API request failed."""

    def __init__(self, message: str, status_code: int = None, response: dict = None):
        super().__init__(message)
        self.status_code = status_code
        self.response = response


class ValidationError(TransivaError):
    """Request validation failed."""
    pass


class WebSocketError(TransivaError):
    """WebSocket connection error."""
    pass


# Deprecated name, kept so existing code keeps working.
HyperSDKError = TransivaError
