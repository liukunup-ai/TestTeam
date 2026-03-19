// Test Report Types

export type TestStatus = 'passed' | 'failed' | 'skipped' | 'pending';

export interface TestCase {
  id: string;
  name: string;
  status: TestStatus;
  duration?: number;
  error?: string;
  stackTrace?: string;
  steps?: TestStep[];
}

export interface TestStep {
  id: string;
  action: string;
  expected: string;
  actual?: string;
  status: TestStatus;
  screenshot?: string;
}

export interface TestSummary {
  total: number;
  passed: number;
  failed: number;
  skipped: number;
  duration: number;
}

export interface TestReport {
  id: string;
  title: string;
  timestamp: string;
  summary: TestSummary;
  testCases: TestCase[];
}

// Component Props Types

export interface SummaryProps {
  summary: TestSummary;
  className?: string;
}

export interface ReportViewProps {
  report: TestReport;
  className?: string;
}
