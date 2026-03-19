import React, { useState } from 'react';
import { Summary } from './Summary';
import type { ReportViewProps, TestCase, TestStatus } from './types';

export function ReportView({ report, className = '' }: ReportViewProps) {
  const [expandedCase, setExpandedCase] = useState<string | null>(null);
  const [filter, setFilter] = useState<TestStatus | 'all'>('all');

  const filteredCases = report.testCases.filter(
    (testCase) => filter === 'all' || testCase.status === filter
  );

  const toggleExpand = (id: string) => {
    setExpandedCase((prev) => (prev === id ? null : id));
  };

  const formatTimestamp = (timestamp: string) => {
    const date = new Date(timestamp);
    return date.toLocaleString('zh-CN', {
      year: 'numeric',
      month: '2-digit',
      day: '2-digit',
      hour: '2-digit',
      minute: '2-digit',
    });
  };

  const getStatusIcon = (status: TestStatus) => {
    switch (status) {
      case 'passed':
        return (
          <svg className="w-5 h-5 text-emerald-500" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
            <path strokeLinecap="round" strokeLinejoin="round" d="M5 13l4 4L19 7" />
          </svg>
        );
      case 'failed':
        return (
          <svg className="w-5 h-5 text-red-500" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
            <path strokeLinecap="round" strokeLinejoin="round" d="M6 18L18 6M6 6l12 12" />
          </svg>
        );
      case 'skipped':
        return (
          <svg className="w-5 h-5 text-amber-500" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
            <path strokeLinecap="round" strokeLinejoin="round" d="M10 14l2-2m0 0l2-2m-2 2l-2-2m2 2l2 2m7-2a9 9 0 11-18 0 9 9 0 0118 0z" />
          </svg>
        );
      case 'pending':
        return (
          <svg className="w-5 h-5 text-stone-400" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
            <path strokeLinecap="round" strokeLinejoin="round" d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z" />
          </svg>
        );
    }
  };

  const getStatusBadgeClass = (status: TestStatus) => {
    switch (status) {
      case 'passed':
        return 'bg-emerald-100 text-emerald-700';
      case 'failed':
        return 'bg-red-100 text-red-700';
      case 'skipped':
        return 'bg-amber-100 text-amber-700';
      case 'pending':
        return 'bg-stone-100 text-stone-600';
    }
  };

  const getStatusLabel = (status: TestStatus) => {
    switch (status) {
      case 'passed':
        return '通过';
      case 'failed':
        return '失败';
      case 'skipped':
        return '跳过';
      case 'pending':
        return '待执行';
    }
  };

  return (
    <div className={`space-y-6 ${className}`}>
      {/* Header */}
      <div className="bg-white rounded-xl border border-stone-200 p-6">
        <div className="flex items-start justify-between">
          <div>
            <h2 className="text-xl font-semibold text-stone-800 mb-2">{report.title}</h2>
            <p className="text-sm text-stone-500">报告ID: {report.id}</p>
            <p className="text-sm text-stone-500">生成时间: {formatTimestamp(report.timestamp)}</p>
          </div>
        </div>
      </div>

      {/* Summary */}
      <Summary summary={report.summary} />

      {/* Test Cases */}
      <div className="bg-white rounded-xl border border-stone-200 overflow-hidden">
        {/* Filter */}
        <div className="flex items-center gap-2 px-6 py-4 border-b border-stone-200 bg-stone-50/50">
          <span className="text-sm font-medium text-stone-600">筛选:</span>
          {(['all', 'passed', 'failed', 'skipped', 'pending'] as const).map((status) => (
            <button
              key={status}
              onClick={() => setFilter(status)}
              className={`px-3 py-1.5 text-sm rounded-lg transition-colors ${
                filter === status
                  ? 'bg-stone-800 text-white'
                  : 'bg-white text-stone-600 hover:bg-stone-100 border border-stone-200'
              }`}
            >
              {status === 'all' ? '全部' : getStatusLabel(status)}
            </button>
          ))}
          <span className="ml-auto text-sm text-stone-500">
            显示 {filteredCases.length} / {report.testCases.length} 条
          </span>
        </div>

        {/* Test Case List */}
        <div className="divide-y divide-stone-100">
          {filteredCases.length === 0 ? (
            <div className="flex flex-col items-center justify-center py-12 text-center">
              <svg className="w-12 h-12 text-stone-300 mb-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={1.5}>
                <path strokeLinecap="round" strokeLinejoin="round" d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />
              </svg>
              <p className="text-stone-500">没有符合条件的测试用例</p>
            </div>
          ) : (
            filteredCases.map((testCase) => (
              <TestCaseItem
                key={testCase.id}
                testCase={testCase}
                isExpanded={expandedCase === testCase.id}
                onToggle={() => toggleExpand(testCase.id)}
                getStatusIcon={getStatusIcon}
                getStatusBadgeClass={getStatusBadgeClass}
                getStatusLabel={getStatusLabel}
              />
            ))
          )}
        </div>
      </div>
    </div>
  );
}

interface TestCaseItemProps {
  testCase: TestCase;
  isExpanded: boolean;
  onToggle: () => void;
  getStatusIcon: (status: TestStatus) => React.ReactNode;
  getStatusBadgeClass: (status: TestStatus) => string;
  getStatusLabel: (status: TestStatus) => string;
}

function TestCaseItem({
  testCase,
  isExpanded,
  onToggle,
  getStatusIcon,
  getStatusBadgeClass,
  getStatusLabel,
}: TestCaseItemProps) {
  return (
    <div className="hover:bg-stone-50/50 transition-colors">
      <button
        onClick={onToggle}
        className="w-full flex items-center gap-4 px-6 py-4 text-left"
      >
        {getStatusIcon(testCase.status)}
        <div className="flex-1 min-w-0">
          <p className="font-medium text-stone-800 truncate">{testCase.name}</p>
          {testCase.duration && (
            <p className="text-xs text-stone-500 mt-0.5">{testCase.duration}ms</p>
          )}
        </div>
        <span className={`px-2.5 py-1 text-xs font-medium rounded-full ${getStatusBadgeClass(testCase.status)}`}>
          {getStatusLabel(testCase.status)}
        </span>
        <svg
          className={`w-5 h-5 text-stone-400 transition-transform ${isExpanded ? 'rotate-180' : ''}`}
          fill="none"
          viewBox="0 0 24 24"
          stroke="currentColor"
          strokeWidth={2}
        >
          <path strokeLinecap="round" strokeLinejoin="round" d="M19 9l-7 7-7-7" />
        </svg>
      </button>

      {/* Expanded Details */}
      {isExpanded && (
        <div className="px-6 pb-4 pt-2 border-t border-stone-100 bg-stone-50/30">
          {testCase.error && (
            <div className="mb-4 p-3 bg-red-50 border border-red-200 rounded-lg">
              <p className="text-sm font-medium text-red-800 mb-1">错误信息:</p>
              <p className="text-sm text-red-700 font-mono whitespace-pre-wrap">{testCase.error}</p>
            </div>
          )}

          {testCase.stackTrace && (
            <div className="mb-4">
              <p className="text-sm font-medium text-stone-700 mb-1">堆栈跟踪:</p>
              <pre className="text-xs text-stone-600 font-mono bg-stone-100 p-3 rounded-lg overflow-x-auto whitespace-pre-wrap">
                {testCase.stackTrace}
              </pre>
            </div>
          )}

          {testCase.steps && testCase.steps.length > 0 && (
            <div>
              <p className="text-sm font-medium text-stone-700 mb-2">测试步骤:</p>
              <div className="space-y-2">
                {testCase.steps.map((step, index) => (
                  <div
                    key={step.id}
                    className={`p-3 rounded-lg border ${
                      step.status === 'passed'
                        ? 'bg-emerald-50 border-emerald-200'
                        : step.status === 'failed'
                        ? 'bg-red-50 border-red-200'
                        : 'bg-stone-50 border-stone-200'
                    }`}
                  >
                    <div className="flex items-center gap-2 mb-1">
                      <span className="text-xs font-medium text-stone-500">#{index + 1}</span>
                      <span className="text-sm font-medium text-stone-800">{step.action}</span>
                    </div>
                    <p className="text-xs text-stone-600">
                      期望: <span className="text-stone-800">{step.expected}</span>
                    </p>
                    {step.actual && (
                      <p className="text-xs text-stone-600">
                        实际: <span className="text-stone-800">{step.actual}</span>
                      </p>
                    )}
                  </div>
                ))}
              </div>
            </div>
          )}

          {!testCase.error && !testCase.stackTrace && (!testCase.steps || testCase.steps.length === 0) && (
            <p className="text-sm text-stone-500 italic">无详细错误信息</p>
          )}
        </div>
      )}
    </div>
  );
}
