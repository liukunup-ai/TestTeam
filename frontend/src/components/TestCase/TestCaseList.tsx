export type TestCaseStatus = 'passed' | 'failed' | 'pending' | 'running';

export interface TestCase {
  id: string;
  title: string;
  description: string;
  status: TestCaseStatus;
  priority: 'low' | 'medium' | 'high' | 'critical';
  tags: string[];
  createdAt: string;
  updatedAt: string;
  steps?: TestCaseStep[];
  expectedResult?: string;
  actualResult?: string;
}

export interface TestCaseStep {
  id: string;
  order: number;
  action: string;
  expected: string;
}

export interface TestCaseListProps {
  testCases: TestCase[];
  selectedId?: string;
  onSelect: (id: string) => void;
  onCreateNew?: () => void;
  isLoading?: boolean;
}

const statusConfig: Record<TestCaseStatus, { label: string; bg: string; text: string; dot: string }> = {
  passed: { label: '通过', bg: 'bg-emerald-50', text: 'text-emerald-700', dot: 'bg-emerald-500' },
  failed: { label: '失败', bg: 'bg-rose-50', text: 'text-rose-700', dot: 'bg-rose-500' },
  pending: { label: '待测试', bg: 'bg-stone-50', text: 'text-stone-600', dot: 'bg-stone-400' },
  running: { label: '运行中', bg: 'bg-amber-50', text: 'text-amber-700', dot: 'bg-amber-500' },
};

const priorityConfig: Record<TestCase['priority'], { label: string; color: string }> = {
  low: { label: '低', color: 'text-stone-400' },
  medium: { label: '中', color: 'text-blue-500' },
  high: { label: '高', color: 'text-orange-500' },
  critical: { label: '紧急', color: 'text-rose-600' },
};

export function TestCaseList({ testCases, selectedId, onSelect, onCreateNew, isLoading }: TestCaseListProps) {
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

  return (
    <div className="flex flex-col h-full bg-white rounded-xl border border-stone-200 shadow-sm">
      {/* Header */}
      <div className="flex items-center justify-between px-5 py-4 border-b border-stone-200">
        <div className="flex items-center gap-3">
          <div className="w-9 h-9 rounded-lg bg-gradient-to-br from-teal-500 to-emerald-600 flex items-center justify-center shadow-sm">
            <svg className="w-5 h-5 text-white" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={1.5}>
              <path strokeLinecap="round" strokeLinejoin="round" d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />
            </svg>
          </div>
          <div>
            <h2 className="text-base font-semibold text-stone-800">测试用例</h2>
            <p className="text-xs text-stone-500">{testCases.length} 个用例</p>
          </div>
        </div>
        {onCreateNew && (
          <button
            onClick={onCreateNew}
            className="flex items-center gap-1.5 px-3 py-1.5 text-sm font-medium text-white bg-stone-800 rounded-lg hover:bg-stone-700 transition-colors"
          >
            <svg className="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
              <path strokeLinecap="round" strokeLinejoin="round" d="M12 4v16m8-8H4" />
            </svg>
            新建
          </button>
        )}
      </div>

      {/* List */}
      <div className="flex-1 overflow-y-auto">
        {testCases.length === 0 ? (
          <div className="flex flex-col items-center justify-center h-48 text-center px-4">
            <div className="w-12 h-12 mb-3 rounded-xl bg-stone-100 flex items-center justify-center">
              <svg className="w-6 h-6 text-stone-400" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={1.5}>
                <path strokeLinecap="round" strokeLinejoin="round" d="M19.5 14.25v-2.625a3.375 3.375 0 00-3.375-3.375h-1.5A1.125 1.125 0 0113.5 7.125v-1.5a3.375 3.375 0 00-3.375-3.375H8.25m0 12.75h7.5m-7.5 3H12M10.5 2.25H5.625c-.621 0-1.125.504-1.125 1.125v17.25c0 .621.504 1.125 1.125 1.125h12.75c.621 0 1.125-.504 1.125-1.125V11.25a9 9 0 00-9-9z" />
              </svg>
            </div>
            <p className="text-sm text-stone-500">暂无测试用例</p>
            <p className="text-xs text-stone-400 mt-1">点击新建按钮创建第一个用例</p>
          </div>
        ) : (
          <ul className="divide-y divide-stone-100">
            {testCases.map((testCase) => {
              const status = statusConfig[testCase.status];
              const priority = priorityConfig[testCase.priority];
              const isSelected = selectedId === testCase.id;

              return (
                <li key={testCase.id}>
                  <button
                    onClick={() => onSelect(testCase.id)}
                    className={`w-full text-left px-5 py-4 transition-all duration-200 hover:bg-stone-50 ${
                      isSelected ? 'bg-stone-50' : ''
                    }`}
                  >
                    <div className="flex items-start justify-between gap-3">
                      <div className="flex-1 min-w-0">
                        <div className="flex items-center gap-2 mb-1">
                          <span className={`w-1.5 h-1.5 rounded-full ${status.dot}`} />
                          <h3 className={`text-sm font-medium truncate ${isSelected ? 'text-stone-900' : 'text-stone-700'}`}>
                            {testCase.title}
                          </h3>
                        </div>
                        <p className="text-xs text-stone-500 line-clamp-2 mb-2">{testCase.description}</p>
                        <div className="flex items-center gap-2 flex-wrap">
                          <span className={`inline-flex items-center px-2 py-0.5 rounded text-xs font-medium ${status.bg} ${status.text}`}>
                            {status.label}
                          </span>
                          <span className={`text-xs font-medium ${priority.color}`}>
                            {priority.label}
                          </span>
                          {testCase.tags.slice(0, 2).map((tag) => (
                            <span key={tag} className="text-xs text-stone-400 bg-stone-100 px-1.5 py-0.5 rounded">
                              {tag}
                            </span>
                          ))}
                        </div>
                      </div>
                      <span className="text-xs text-stone-400 whitespace-nowrap">
                        {new Date(testCase.updatedAt).toLocaleDateString('zh-CN', { month: 'short', day: 'numeric' })}
                      </span>
                    </div>
                  </button>
                </li>
              );
            })}
          </ul>
        )}
      </div>
    </div>
  );
}
