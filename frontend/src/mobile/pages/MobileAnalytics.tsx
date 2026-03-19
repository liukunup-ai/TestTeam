
import { MobileCard } from '../components/MobileCard';

export function MobileAnalytics() {
  return (
    <div className="p-4 space-y-4">
      <MobileCard>
        <h3 className="font-medium text-gray-900 mb-3">Test Results</h3>
        <div className="space-y-3">
          <div className="flex justify-between items-center">
            <span className="text-sm text-gray-500">Pass Rate</span>
            <span className="font-semibold text-green-600">92%</span>
          </div>
          <div className="flex justify-between items-center">
            <span className="text-sm text-gray-500">Total Runs</span>
            <span className="font-semibold text-gray-900">1,234</span>
          </div>
          <div className="flex justify-between items-center">
            <span className="text-sm text-gray-500">Avg Duration</span>
            <span className="font-semibold text-gray-900">2m 34s</span>
          </div>
        </div>
      </MobileCard>

      <MobileCard>
        <h3 className="font-medium text-gray-900 mb-3">This Week</h3>
        <div className="space-y-3">
          <div className="flex justify-between items-center">
            <span className="text-sm text-gray-500">Tests Run</span>
            <span className="font-semibold text-gray-900">89</span>
          </div>
          <div className="flex justify-between items-center">
            <span className="text-sm text-gray-500">Passed</span>
            <span className="font-semibold text-green-600">82</span>
          </div>
          <div className="flex justify-between items-center">
            <span className="text-sm text-gray-500">Failed</span>
            <span className="font-semibold text-red-600">7</span>
          </div>
        </div>
      </MobileCard>
    </div>
  );
}
