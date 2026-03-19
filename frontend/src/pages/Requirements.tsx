import { useState } from 'react';

interface Requirement {
  id: string;
  title: string;
  status: 'draft' | 'review' | 'approved' | 'rejected';
  priority: 'low' | 'medium' | 'high';
  createdAt: string;
}

const mockRequirements: Requirement[] = [
  { id: 'REQ-001', title: 'User login functionality', status: 'approved', priority: 'high', createdAt: '2024-01-15' },
  { id: 'REQ-002', title: 'Password reset flow', status: 'review', priority: 'medium', createdAt: '2024-01-16' },
  { id: 'REQ-003', title: 'Dashboard analytics', status: 'draft', priority: 'low', createdAt: '2024-01-17' },
];

export function Requirements() {
  const [requirements] = useState<Requirement[]>(mockRequirements);
  const [search, setSearch] = useState('');

  const filtered = requirements.filter(r => 
    r.title.toLowerCase().includes(search.toLowerCase()) ||
    r.id.toLowerCase().includes(search.toLowerCase())
  );

  return (
    <div className="p-6">
      <div className="flex justify-between items-center mb-6">
        <h1 className="text-2xl font-bold">Requirements</h1>
        <button className="bg-blue-600 text-white px-4 py-2 rounded hover:bg-blue-700">
          + Add Requirement
        </button>
      </div>

      <div className="mb-4">
        <input
          type="text"
          placeholder="Search requirements..."
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          className="w-full max-w-md px-4 py-2 border rounded-lg"
        />
      </div>

      <div className="bg-white rounded-lg shadow overflow-hidden">
        <table className="w-full">
          <thead className="bg-gray-50">
            <tr>
              <th className="px-4 py-3 text-left text-sm font-semibold">ID</th>
              <th className="px-4 py-3 text-left text-sm font-semibold">Title</th>
              <th className="px-4 py-3 text-left text-sm font-semibold">Status</th>
              <th className="px-4 py-3 text-left text-sm font-semibold">Priority</th>
              <th className="px-4 py-3 text-left text-sm font-semibold">Created</th>
            </tr>
          </thead>
          <tbody>
            {filtered.map((req) => (
              <tr key={req.id} className="border-t hover:bg-gray-50">
                <td className="px-4 py-3 text-sm">{req.id}</td>
                <td className="px-4 py-3 text-sm">{req.title}</td>
                <td className="px-4 py-3 text-sm">
                  <span className={`px-2 py-1 rounded text-xs ${
                    req.status === 'approved' ? 'bg-green-100 text-green-800' :
                    req.status === 'review' ? 'bg-yellow-100 text-yellow-800' :
                    req.status === 'rejected' ? 'bg-red-100 text-red-800' :
                    'bg-gray-100 text-gray-800'
                  }`}>
                    {req.status}
                  </span>
                </td>
                <td className="px-4 py-3 text-sm">
                  <span className={`px-2 py-1 rounded text-xs ${
                    req.priority === 'high' ? 'bg-red-100 text-red-800' :
                    req.priority === 'medium' ? 'bg-yellow-100 text-yellow-800' :
                    'bg-blue-100 text-blue-800'
                  }`}>
                    {req.priority}
                  </span>
                </td>
                <td className="px-4 py-3 text-sm text-gray-500">{req.createdAt}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
