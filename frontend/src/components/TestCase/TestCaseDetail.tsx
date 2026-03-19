import React from 'react';
import type { TestCase, TestCaseStatus, TestCaseStep } from './TestCaseList';

export interface TestCaseDetailProps {
  testCase: TestCase | null;
  onBack?: () => void;
  onEdit?: (id: string) => void;
  onDelete?: (id: string) => void;
  onRun?: (id: string) => void;
  isLoading?: boolean;
}

const statusConfig: Record<TestCaseStatus, { label: string; bg: string; text: string; border: string; icon: React.ReactNode }> = {
  passed: { 
    label: '通过', 
    bg: 'bg-emerald-50', 
    text: 'text-emerald-700', 
    border: 'border-emerald-200',
    icon: <svg className="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}><path strokeLinecap="round" strokeLinejoin="round" d="M4.5 12.75l6 6 9-13.5" /></svg>
  },
  failed: { 
    label: '失败', 
    bg: 'bg-rose-50', 
    text: 'text-rose-700', 
    border: 'border-rose-200',
    icon: <svg className="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}><path strokeLinecap="round" strokeLinejoin="round" d="M6 18L18 6M6 6l12 12" /></svg>
  },
  pending: { 
    label: '待测试', 
    bg: 'bg-stone-50', 
    text: 'text-stone-600', 
    border: 'border-stone-200',
    icon: <svg className="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}><path strokeLinecap="round" strokeLinejoin="round" d="M12 6v6h4.5m4.5 0a9 9 0 11-18 0 9 9 0 0118 0z" /></svg>
  },
  running: { 
    label: '运行中', 
    bg: 'bg-amber-50', 
    text: 'text-amber-700', 
    border: 'border-amber-200',
    icon: <svg className="w-5 h-5 animate-spin" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}><path strokeLinecap="round" strokeLinejoin="round" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" /></svg>
  },
};

const priorityConfig: Record<TestCase['priority'], { label: string; color: string; bg: string }> = {
  low: { label: '低优先级', color: 'text-stone-500', bg: 'bg-stone-100' },
  medium: { label: '中优先级', color: 'text-blue-600', bg: 'bg-blue-50' },
  high: { label: '高优先级', color: 'text-orange-600', bg: 'bg-orange-50' },
  critical: { label: '紧急', color: 'text-rose-600', bg: 'bg-rose-50' },
};

function StepItem({ step, isLast }: { step: TestCaseStep; isLast: boolean }) {
  return (
    <div className="relative flex gap-4 pb-8">
      {!isLast && (
        <div className="absolute left-[11px] top-6 bottom-0 w-0.5 bg-stone-200" />
      )}
      <div className="relative flex-shrink-0 w-6 h-6 rounded-full bg-stone-800 text-white text-xs flex items-center justify-center font-medium">
        {step.order}
      </div>
      <div className="flex-1 pt-0.5">
        <p className="text-sm font-medium text-stone-800">{step.action}</p>
        <p className="text-xs text-stone-500 mt-1">预期: {step.expected}</p>
      </div>
    </div>
  );
}

export function TestCaseDetail({ testCase, onBack, onEdit, onDelete, onRun, isLoading }: TestCaseDetailProps) {
  if (isLoading) {
    return (
      <div className="flex items-center justify-center h-64">
        <div className="flex flex-col items-center gap-3">
          <div className="w-8 h-8 border-2 border-stone-200 border-t-stone-600 rounded-full animate-spin" />
          <span className="text-sm text-stone-500">加载中...</span>
        </div>
      </div>
    );
  }

  if (!testCase) {
    return (
      <div className="flex flex-col items-center justify-center h-full bg-stone-50/50 rounded-xl border border-stone-200 border-dashed">
        <div className="w-16 h-16 mb-4 rounded-2xl bg-stone-100 flex items-center justify-center">
          <svg className="w-8 h-8 text-stone-400" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={1.5}>
            <path strokeLinecap="round" strokeLinejoin="round" d="M19.5 14.25v-2.625a3.375 3.375 0 00-3.375-3.375h-1.5A1.125 1.125 0 0113.5 7.125v-1.5a3.375 3.375 0 00-3.375-3.375H8.25m0 12.75h7.5m-7.5 3H12M10.5 2.25H5.625c-.621 0-1.125.504-1.125 1.125v17.25c0 .621.504 1.125 1.125 1.125h12.75c.621 0 1.125-.504 1.125-1.125V11.25a9 9 0 00-9-9z" />
          </svg>
        </div>
        <h3 className="text-base font-medium text-stone-600 mb-1">选择测试用例</h3>
        <p className="text-sm text-stone-400">从左侧列表选择要查看的用例</p>
      </div>
    );
  }

  const status = statusConfig[testCase.status];
  const priority = priorityConfig[testCase.priority];

  return (
    <div className="flex flex-col h-full bg-white rounded-xl border border-stone-200 shadow-sm overflow-hidden">
      {/* Header */}
      <div className="flex items-center justify-between px-6 py-4 border-b border-stone-200 bg-stone-50/50">
        <div className="flex items-center gap-4">
          {onBack && (
            <button
              onClick={onBack}
              className="p-1.5 rounded-lg hover:bg-stone-200 transition-colors"
            >
              <svg className="w-5 h-5 text-stone-600" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
                <path strokeLinecap="round" strokeLinejoin="round" d="M10.5 19.5L3 12m0 0l7.5-7.5M3 12h18" />
              </svg>
            </button>
          )}
          <div>
            <h2 className="text-lg font-semibold text-stone-800">{testCase.title}</h2>
            <div className="flex items-center gap-2 mt-1">
              <span className={`inline-flex items-center gap-1 px-2.5 py-1 rounded-lg text-xs font-medium ${status.bg} ${status.text}`}>
                {status.icon}
                {status.label}
              </span>
              <span className={`px-2.5 py-1 rounded-lg text-xs font-medium ${priority.bg} ${priority.color}`}>
                {priority.label}
              </span>
              <span className="text-xs text-stone-400">
                更新于 {new Date(testCase.updatedAt).toLocaleString('zh-CN')}
              </span>
            </div>
          </div>
        </div>
        <div className="flex items-center gap-2">
          {onRun && (
            <button
              onClick={() => onRun(testCase.id)}
              className="flex items-center gap-1.5 px-3 py-1.5 text-sm font-medium text-white bg-emerald-600 rounded-lg hover:bg-emerald-500 transition-colors"
            >
              <svg className="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
                <path strokeLinecap="round" strokeLinejoin="round" d="M5.25 5.653c0-.856.917-1.398 1.667-.986l11.54 6.348a1.125 1.125 0 010 1.971l-11.54 6.347a1.125 1.125 0 01-1.667-.985V5.653z" />
              </svg>
              运行
            </button>
          )}
          {onEdit && (
            <button
              onClick={() => onEdit(testCase.id)}
              className="p-2 text-stone-500 hover:text-stone-700 hover:bg-stone-100 rounded-lg transition-colors"
            >
              <svg className="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
                <path strokeLinecap="round" strokeLinejoin="round" d="M16.862 4.487l1.687-1.688a1.875 1.875 0 112.652 2.652L10.582 16.07a4.5 4.5 0 01-1.897 1.13L6 18l.8-2.685a4.5 4.5 0 011.13-1.897l8.932-8.931zm0 0L19.5 7.125M18 14v4.75A2.25 2.25 0 0115.75 21H5.25A2.25 2.25 0 013 18.75V8.25A2.25 2.25 0 015.25 6H10" />
              </svg>
            </button>
          )}
          {onDelete && (
            <button
              onClick={() => onDelete(testCase.id)}
              className="p-2 text-stone-400 hover:text-rose-600 hover:bg-rose-50 rounded-lg transition-colors"
            >
              <svg className="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
                <path strokeLinecap="round" strokeLinejoin="round" d="M14.74 9l-.346 9m-4.788 0L9.26 9m9.968-3.21c.342.052.682.107 1.022.166m-1.022-.165L18.16 19.673a2.25 2.25 0 01-2.244 2.077H8.084a2.25 2.25 0 01-2.244-2.077L4.772 5.79m14.456 0a48.108 48.108 0 00-3.478-.397m-12 .562c.34-.059.68-.114 1.022-.165m0 0a48.11 48.11 0 013.478-.397m7.5 0v-.916c0-1.18-.91-2.164-2.09-2.201a51.964 51.964 0 00-3.32 0c-1.18.037-2.09 1.022-2.09 2.201v.916m7.5 0a48.667 48.667 0 00-7.5 0" />
              </svg>
            </button>
          )}
        </div>
      </div>

      {/* Content */}
      <div className="flex-1 overflow-y-auto p-6 space-y-6">
        {/* Tags */}
        {testCase.tags.length > 0 && (
          <div className="flex items-center gap-2 flex-wrap">
            {testCase.tags.map((tag) => (
              <span key={tag} className="inline-flex items-center px-2.5 py-1 rounded-md text-xs font-medium bg-stone-100 text-stone-600">
                {tag}
              </span>
            ))}
          </div>
        )}

        {/* Description */}
        <div>
          <h3 className="text-sm font-semibold text-stone-800 mb-2">描述</h3>
          <p className="text-sm text-stone-600 leading-relaxed">{testCase.description}</p>
        </div>

        {/* Test Steps */}
        {testCase.steps && testCase.steps.length > 0 && (
          <div>
            <h3 className="text-sm font-semibold text-stone-800 mb-4">测试步骤</h3>
            <div className="pl-1">
              {testCase.steps.map((step, index) => (
                <StepItem 
                  key={step.id} 
                  step={step} 
                  isLast={index === testCase.steps!.length - 1} 
                />
              ))}
            </div>
          </div>
        )}

        {/* Expected Result */}
        {testCase.expectedResult && (
          <div>
            <h3 className="text-sm font-semibold text-stone-800 mb-2">预期结果</h3>
            <div className="p-4 bg-emerald-50/50 border border-emerald-100 rounded-lg">
              <p className="text-sm text-stone-700">{testCase.expectedResult}</p>
            </div>
          </div>
        )}

        {/* Actual Result (if failed) */}
        {testCase.actualResult && (
          <div>
            <h3 className="text-sm font-semibold text-stone-800 mb-2">实际结果</h3>
            <div className={`p-4 border rounded-lg ${testCase.status === 'failed' ? 'bg-rose-50/50 border-rose-100' : 'bg-stone-50 border-stone-200'}`}>
              <p className="text-sm text-stone-700">{testCase.actualResult}</p>
            </div>
          </div>
        )}
      </div>

      {/* Footer */}
      <div className="px-6 py-4 border-t border-stone-200 bg-stone-50/50">
        <div className="flex items-center justify-between text-xs text-stone-500">
          <span>ID: {testCase.id}</span>
          <span>创建于 {new Date(testCase.createdAt).toLocaleString('zh-CN')}</span>
        </div>
      </div>
    </div>
  );
}
