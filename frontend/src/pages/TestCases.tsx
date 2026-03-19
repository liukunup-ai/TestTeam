import { useState } from 'react';

interface TestCase {
  id: string;
  name: string;
  status: 'passed' | 'failed' | 'pending' | 'blocked';
  suite: string;
}

const mockTestCases: TestCase[] = [
  { id: 'TC-001', name: 'Login with valid credentials', status: 'passed', suite: 'Auth' },
  { id: 'TC-002', name: 'Login with invalid credentials', status: 'passed', suite: 'Auth' },
  { id: 'TC-003', name: 'Password reset', status: 'failed', suite: 'Auth' },
  { id: 'TC-004', name: 'Dashboard load', status: 'pending', suite: 'UI' },
  { id: 'TC-005', name: 'Navigation menu', status: 'passed', suite: 'UI' },
];

export function TestCases() {
  const [testCases] = useState<TestCase[]>(mockTestCases);
  const [selectedSuite, setSelectedSuite] = useState<string>('all');

  const suites = ['all', ...new Set(testCases.map(tc => tc.suite))];
  const filtered = selectedSuite === 'all' 
    ? testCases 
    : testCases.filter(tc => tc.suite === selectedSuite);

  return (
    <div className="p-6">
      <div className="flex justify-between items-center mb-6">
        <h1 className="text-2xl font-bold">Test Cases</h1>
        <button className="bg-blue-600 text-white px-4 py-2 rounded hover:bg-blue-700">
          + Add Test Case
        </button>
      </div>

      <div className="mb-4 flex gap-2">
        {suites.map(suite => (
          <button
            key={suite}
            onClick={() => setSelectedSuite(suite)}
            className={`px-3 py-1 rounded ${
              selectedSuite === suite 
                ? 'bg-blue-600 text-white' 
                : 'bg-gray-200 text-gray-700 hover:bg-gray-300'
            }`}
          >
            {suite === 'all' ? 'All' : suite}
          </button>
        ))}
      </div>

      <div className="bg-white rounded-lg shadow">
        {filtered.map((tc, idx) => (
          <div key={tc.id} className={`p-4 border-b ${idx === 0 ? '' : 'border-t'}`}>
            <div className="flex justify-between items-center">
              <div>
                <span className="text-sm text-gray-500">{tc.id}</span>
                <h3 className="font-medium">{tc.name}</h3>
                <span className="text-xs text-gray-400">{tc.suite}</span>
              </div>
              <span className={`px-2 py-1 rounded text-xs ${
                tc.status === 'passed' ? 'bg-green-100 text-green-800' :
                tc.status === 'failed' ? 'bg-red-100 text-red-800' :
                tc.status === 'blocked' ? 'bg-gray-100 text-gray-800' :
                'bg-yellow-100 text-yellow-800'
              }`}>
                {tc.status}
              </span>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}
