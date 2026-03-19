
import { MobileCard } from '../components/MobileCard';

export function MobileDashboard() {
  return (
    <div className="p-4 space-y-4">
      <MobileCard>
        <div className="flex items-center justify-between">
          <div>
            <p className="text-sm text-gray-500">Active Sessions</p>
            <p className="text-2xl font-bold text-gray-900">3</p>
          </div>
          <div className="w-12 h-12 rounded-full bg-indigo-100 flex items-center justify-center">
            <span className="text-indigo-600 font-semibold">12</span>
          </div>
        </div>
      </MobileCard>

      <MobileCard>
        <div className="flex items-center justify-between">
          <div>
            <p className="text-sm text-gray-500">Test Cases</p>
            <p className="text-2xl font-bold text-gray-900">156</p>
          </div>
          <div className="w-12 h-12 rounded-full bg-green-100 flex items-center justify-center">
            <span className="text-green-600 font-semibold">89%</span>
          </div>
        </div>
      </MobileCard>

      <MobileCard>
        <div className="flex items-center justify-between">
          <div>
            <p className="text-sm text-gray-500">Reports</p>
            <p className="text-2xl font-bold text-gray-900">24</p>
          </div>
          <div className="w-12 h-12 rounded-full bg-blue-100 flex items-center justify-center">
            <span className="text-blue-600 font-semibold">+5</span>
          </div>
        </div>
      </MobileCard>

      <h2 className="text-lg font-semibold text-gray-900 mt-6">Quick Actions</h2>
      <div className="grid grid-cols-2 gap-3">
        <MobileCard onClick={() => {}} className="text-center">
          <div className="flex flex-col items-center gap-2">
            <div className="w-10 h-10 rounded-lg bg-indigo-600 flex items-center justify-center">
              <span className="text-white text-lg">+</span>
            </div>
            <span className="text-sm font-medium text-gray-700">New Project</span>
          </div>
        </MobileCard>
        <MobileCard onClick={() => {}} className="text-center">
          <div className="flex flex-col items-center gap-2">
            <div className="w-10 h-10 rounded-lg bg-green-600 flex items-center justify-center">
              <span className="text-white text-lg">▶</span>
            </div>
            <span className="text-sm font-medium text-gray-700">Run Tests</span>
          </div>
        </MobileCard>
      </div>
    </div>
  );
}
