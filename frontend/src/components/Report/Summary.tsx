import type { SummaryProps } from './types';

export function Summary({ summary, className = '' }: SummaryProps) {
  const { total, passed, failed, skipped, duration } = summary;
  const passRate = total > 0 ? Math.round((passed / total) * 100) : 0;

  const formatDuration = (ms: number) => {
    if (ms < 1000) return `${ms}ms`;
    const seconds = Math.floor(ms / 1000);
    if (seconds < 60) return `${seconds}s`;
    const minutes = Math.floor(seconds / 60);
    const remainingSeconds = seconds % 60;
    return `${minutes}m ${remainingSeconds}s`;
  };

  return (
    <div className={`bg-white rounded-xl border border-stone-200 p-6 ${className}`}>
      <div className="flex items-center justify-between mb-6">
        <h3 className="text-lg font-semibold text-stone-800">测试概览</h3>
        <span className="text-sm text-stone-500">{formatDuration(duration)}</span>
      </div>

      {/* Pass Rate */}
      <div className="mb-6">
        <div className="flex items-center justify-between mb-2">
          <span className="text-sm font-medium text-stone-600">通过率</span>
          <span className={`text-lg font-bold ${passRate >= 80 ? 'text-emerald-600' : passRate >= 50 ? 'text-amber-600' : 'text-red-600'}`}>
            {passRate}%
          </span>
        </div>
        <div className="h-2 bg-stone-100 rounded-full overflow-hidden">
          <div
            className={`h-full rounded-full transition-all duration-500 ${
              passRate >= 80 ? 'bg-emerald-500' : passRate >= 50 ? 'bg-amber-500' : 'bg-red-500'
            }`}
            style={{ width: `${passRate}%` }}
          />
        </div>
      </div>

      {/* Stats Grid */}
      <div className="grid grid-cols-4 gap-4">
        <StatCard
          label="总计"
          value={total}
          color="stone"
        />
        <StatCard
          label="通过"
          value={passed}
          color="emerald"
        />
        <StatCard
          label="失败"
          value={failed}
          color="red"
        />
        <StatCard
          label="跳过"
          value={skipped}
          color="amber"
        />
      </div>
    </div>
  );
}

interface StatCardProps {
  label: string;
  value: number;
  color: 'stone' | 'emerald' | 'red' | 'amber';
}

function StatCard({ label, value, color }: StatCardProps) {
  const colorClasses = {
    stone: 'bg-stone-50 text-stone-700',
    emerald: 'bg-emerald-50 text-emerald-700',
    red: 'bg-red-50 text-red-700',
    amber: 'bg-amber-50 text-amber-700',
  };

  const dotColors = {
    stone: 'bg-stone-400',
    emerald: 'bg-emerald-500',
    red: 'bg-red-500',
    amber: 'bg-amber-500',
  };


  return (
    <div className={`${colorClasses[color]} rounded-lg p-3 text-center`}>
      <div className="flex items-center justify-center gap-1.5 mb-1">
        <span className={`w-2 h-2 rounded-full ${dotColors[color]}`} />
        <span className="text-xs font-medium">{label}</span>
      </div>
      <span className="text-2xl font-bold">{value}</span>
    </div>
  );
}
