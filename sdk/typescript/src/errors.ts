// Copyright 2026 Zyvor AI Labs · https://zyvor.dev
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

/**
 * Transiva error classes
 */

export class TransivaError extends Error {
  constructor(message: string) {
    super(message);
    this.name = 'TransivaError';
  }
}

export class AuthenticationError extends TransivaError {
  constructor(message: string) {
    super(message);
    this.name = 'AuthenticationError';
  }
}

export class JobNotFoundError extends TransivaError {
  constructor(message: string) {
    super(message);
    this.name = 'JobNotFoundError';
  }
}

export class APIError extends TransivaError {
  public statusCode?: number;
  public response?: any;

  constructor(message: string, statusCode?: number, response?: any) {
    super(message);
    this.name = 'APIError';
    this.statusCode = statusCode;
    this.response = response;
  }
}

export class ValidationError extends TransivaError {
  constructor(message: string) {
    super(message);
    this.name = 'ValidationError';
  }
}

export class WebSocketError extends TransivaError {
  constructor(message: string) {
    super(message);
    this.name = 'WebSocketError';
  }
}

/** @deprecated use TransivaError */
export { TransivaError as HyperSDKError };
