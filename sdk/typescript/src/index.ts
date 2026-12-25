// Copyright 2026 Zyvor AI Labs · https://zyvor.dev
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

/**
 * Transiva TypeScript Client
 *
 * VM migration and export platform client library.
 */

import { Transiva } from './client';
export { Transiva };
export { HyperSDK } from './client';
export type { TransivaConfig, HyperSDKConfig } from './client';

export type {
  JobStatus,
  ExportFormat,
  ExportMethod,
  VCenterConfig,
  ExportOptions,
  JobDefinition,
  JobProgress,
  JobResult,
  Job,
  QueryRequest,
  QueryResponse,
  SubmitResponse,
  CancelRequest,
  CancelResponse,
  DaemonStatus,
  ScheduledJob,
  Webhook,
  ErrorResponse,
  HealthResponse,
  CapabilitiesResponse,
  CarbonStatus,
  CarbonForecast,
  CarbonReport,
  CarbonZone,
  CarbonEstimate,
} from './models';

export {
  TransivaError,
  HyperSDKError,
  AuthenticationError,
  JobNotFoundError,
  APIError,
  ValidationError,
  WebSocketError,
} from './errors';

export default { Transiva };
