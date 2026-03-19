import { useState } from 'react';

interface Defect {
  id: string;
  title: string;
  priority: 'low' | 'medium' | 'high' | 'critical';
}

const initialDefects: Record<string, Defect[]> = {
  'todo': [
    { id: 'DEF-001', title: 'Login button not responsive', priority: 'medium' },
    { id: 'DEF-002', title: 'Dropdown menu z-index issue', priority: 'low' },
  ],
  'in-progress': [
    { id: 'DEF-003', title: 'API timeout on large data', priority: 'high' },
  ],
  'done': [
    { id: 'DEF-004', title: 'Header alignment on mobile', priority: 'critical' },
    { id: 'DEF-005', title: 'Text overflow in cards', priority: 'low' },
  ],
};

const columns = [
  { id: 'todo', title: 'To Do', color: 'gray' },
  { id: 'in-progress', title: 'In Progress', color: 'blue' },
  { id: 'done', title: 'Done', color: 'green' },
];

export function Defects() {
  const [defects, setDefects] = useState(initialDefects);

  const getPriorityColor = (priority: string) => {
    switch (priority) {
      case 'critical': return 'bg-red-100 text-red-800 border-red-300';
      case 'high': return 'bg-orange-100 text-orange-800 border-orange-300';
      case 'medium': return 'bg-yellow-100 text-yellow-800 border-yellow-300';
      default: return 'bg-blue-100 text-blue-800 border-blue-300';
    }
  };

  return (
    <div className="p-6">
      <div className="flex justify-between items-center mb-6">
        <h1 className="text-2xl font-bold">Defects</h1>
        <button className="bg-red-600 text-white px-4 py-2 rounded hover:bg-red-700">
          + Report Defect
        </button>
      </div>

      <div className="grid grid-cols-3 gap-4">
        {columns.map(col => (
          <div key={col.id} className="bg-gray-100 rounded-lg p-4">
            <h2 className={`font-semibold mb-4 text-${col.color}-700`}>
              {col.title} <span className="text-gray-500">({defects[col.id]?.length || 0})</span>
            </h2>
            <div className="space-y-3">
              {defects[col.id]?.map(defect => (
                <div key={defect.id} className="bg-white p-3 rounded shadow-sm border-l-4 cursor-move hover:shadow-md">
                  <div className="flex justify-between items-start mb-2">
                    <span className="text-xs text-gray-500">{defect.id}</span>
                    <span className={`text-xs px-2 py-0.5 rounded border ${getPriorityColor(defect.priority)}`}>
                      {defect.priority}
                    </span>
                  </div>
                  <p className="text-sm">{defect.title}</p>
                </div>
              ))}
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}
