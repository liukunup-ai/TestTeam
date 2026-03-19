import { useState } from 'react';
import { MobileCard } from '../components/MobileCard';

type TaskStatus = 'pending' | 'running' | 'completed' | 'failed';

interface Task {
  id: string;
  name: string;
  status: TaskStatus;
  description: string;
  createdAt: string;
  duration?: string;
  progress?: number;
}

const mockTasks: Task[] = [
  {
    id: '1',
    name: 'Login Flow Test',
    status: 'completed',
    description: 'Test user authentication with valid credentials',
    createdAt: '2026-03-14 10:30',
    duration: '2m 15s',
  },
  {
    id: '2',
    name: 'API Integration',
    status: 'running',
    description: 'Verify REST API endpoints response time',
    createdAt: '2026-03-14 11:00',
    progress: 65,
  },
  {
    id: '3',
    name: 'UI Regression',
    status: 'pending',
    description: 'Check visual consistency across breakpoints',
    createdAt: '2026-03-14 11:15',
  },
  {
    id: '4',
    name: 'Database Migration',
    status: 'failed',
    description: 'Migrate user tables to new schema',
    createdAt: '2026-03-14 09:00',
    duration: '1m 30s',
  },
  {
    id: '5',
    name: 'Security Scan',
    status: 'running',
    description: 'Run OWASP security vulnerability checks',
    createdAt: '2026-03-14 10:45',
    progress: 30,
  },
];

const statusConfig: Record<TaskStatus, { label: string; color: string; bg: string }> = {
  pending: { label: 'Pending', color: 'text-gray-600', bg: 'bg-gray-100' },
  running: { label: 'Running', color: 'text-blue-600', bg: 'bg-blue-100' },
  completed: { label: 'Completed', color: 'text-green-600', bg: 'bg-green-100' },
  failed: { label: 'Failed', color: 'text-red-600', bg: 'bg-red-100' },
};

export function MobileTaskCenter() {
  const [selectedTask, setSelectedTask] = useState<Task | null>(null);
  const [tasks, setTasks] = useState<Task[]>(mockTasks);

  const handleRun = (taskId: string) => {
    setTasks(prev =>
      prev.map(t =>
        t.id === taskId ? { ...t, status: 'running' as TaskStatus, progress: 0 } : t
      )
    );
    if (selectedTask?.id === taskId) {
      setSelectedTask({ ...selectedTask, status: 'running', progress: 0 });
    }
  };

  const handleCancel = (taskId: string) => {
    setTasks(prev =>
      prev.map(t =>
        t.id === taskId ? { ...t, status: 'pending' as TaskStatus, progress: undefined } : t
      )
    );
    if (selectedTask?.id === taskId) {
      setSelectedTask({ ...selectedTask, status: 'pending', progress: undefined });
    }
  };

  const handleRetry = (taskId: string) => {
    setTasks(prev =>
      prev.map(t =>
        t.id === taskId ? { ...t, status: 'running' as TaskStatus, progress: 0 } : t
      )
    );
    if (selectedTask?.id === taskId) {
      setSelectedTask({ ...selectedTask, status: 'running', progress: 0 });
    }
  };

  const stats = {
    pending: tasks.filter(t => t.status === 'pending').length,
    running: tasks.filter(t => t.status === 'running').length,
    completed: tasks.filter(t => t.status === 'completed').length,
    failed: tasks.filter(t => t.status === 'failed').length,
  };

  if (selectedTask) {
    return (
      <div className="p-4 space-y-4">
        <button
          onClick={() => setSelectedTask(null)}
          className="flex items-center gap-2 text-gray-600 hover:text-gray-900 mb-2"
        >
          <span className="text-xl">←</span>
          <span>Back to Tasks</span>
        </button>

        <MobileCard>
          <div className="space-y-4">
            <div className="flex items-start justify-between">
              <h2 className="text-xl font-semibold text-gray-900">{selectedTask.name}</h2>
              <span className={`px-3 py-1 rounded-full text-xs font-medium ${statusConfig[selectedTask.status].bg} ${statusConfig[selectedTask.status].color}`}>
                {statusConfig[selectedTask.status].label}
              </span>
            </div>

            <p className="text-gray-600 text-sm">{selectedTask.description}</p>

            <div className="grid grid-cols-2 gap-4 pt-2">
              <div>
                <p className="text-xs text-gray-500">Created At</p>
                <p className="text-sm font-medium text-gray-900">{selectedTask.createdAt}</p>
              </div>
              <div>
                <p className="text-xs text-gray-500">Duration</p>
                <p className="text-sm font-medium text-gray-900">{selectedTask.duration || '--'}</p>
              </div>
            </div>

            {selectedTask.status === 'running' && selectedTask.progress !== undefined && (
              <div>
                <div className="flex justify-between text-sm mb-1">
                  <span className="text-gray-500">Progress</span>
                  <span className="font-medium text-gray-900">{selectedTask.progress}%</span>
                </div>
                <div className="w-full h-2 bg-gray-200 rounded-full overflow-hidden">
                  <div
                    className="h-full bg-blue-600 rounded-full transition-all duration-500"
                    style={{ width: `${selectedTask.progress}%` }}
                  />
                </div>
              </div>
            )}
          </div>
        </MobileCard>

        <div className="flex gap-3">
          {selectedTask.status === 'pending' && (
            <button
              onClick={() => handleRun(selectedTask.id)}
              className="flex-1 py-3 bg-indigo-600 text-white font-medium rounded-lg hover:bg-indigo-700 transition-colors flex items-center justify-center gap-2"
            >
              <span>▶</span>
              Run Task
            </button>
          )}
          {selectedTask.status === 'running' && (
            <button
              onClick={() => handleCancel(selectedTask.id)}
              className="flex-1 py-3 bg-red-600 text-white font-medium rounded-lg hover:bg-red-700 transition-colors flex items-center justify-center gap-2"
            >
              <span>■</span>
              Cancel
            </button>
          )}
          {selectedTask.status === 'failed' && (
            <button
              onClick={() => handleRetry(selectedTask.id)}
              className="flex-1 py-3 bg-indigo-600 text-white font-medium rounded-lg hover:bg-indigo-700 transition-colors flex items-center justify-center gap-2"
            >
              <span>↻</span>
              Retry
            </button>
          )}
          {selectedTask.status === 'completed' && (
            <button
              onClick={() => handleRun(selectedTask.id)}
              className="flex-1 py-3 bg-gray-100 text-gray-700 font-medium rounded-lg hover:bg-gray-200 transition-colors flex items-center justify-center gap-2"
            >
              <span>↻</span>
              Run Again
            </button>
          )}
        </div>
      </div>
    );
  }

  return (
    <div className="p-4 space-y-4">
      <div className="grid grid-cols-4 gap-2">
        <MobileCard className="text-center py-3">
          <p className="text-xl font-bold text-gray-600">{stats.pending}</p>
          <p className="text-xs text-gray-500">Pending</p>
        </MobileCard>
        <MobileCard className="text-center py-3">
          <p className="text-xl font-bold text-blue-600">{stats.running}</p>
          <p className="text-xs text-gray-500">Running</p>
        </MobileCard>
        <MobileCard className="text-center py-3">
          <p className="text-xl font-bold text-green-600">{stats.completed}</p>
          <p className="text-xs text-gray-500">Done</p>
        </MobileCard>
        <MobileCard className="text-center py-3">
          <p className="text-xl font-bold text-red-600">{stats.failed}</p>
          <p className="text-xs text-gray-500">Failed</p>
        </MobileCard>
      </div>

      <h2 className="text-lg font-semibold text-gray-900 mt-6">All Tasks</h2>

      <div className="space-y-3">
        {tasks.map((task) => (
          <MobileCard key={task.id} onClick={() => setSelectedTask(task)}>
            <div className="flex items-start justify-between">
              <div className="flex-1 min-w-0">
                <h3 className="font-medium text-gray-900 truncate">{task.name}</h3>
                <p className="text-sm text-gray-500 truncate">{task.description}</p>
                <div className="flex items-center gap-3 mt-2">
                  <span className={`px-2 py-0.5 rounded-full text-xs font-medium ${statusConfig[task.status].bg} ${statusConfig[task.status].color}`}>
                    {statusConfig[task.status].label}
                  </span>
                  <span className="text-xs text-gray-400">{task.createdAt}</span>
                  {task.duration && (
                    <span className="text-xs text-gray-400">{task.duration}</span>
                  )}
                </div>
                {task.status === 'running' && task.progress !== undefined && (
                  <div className="mt-2">
                    <div className="w-full h-1.5 bg-gray-200 rounded-full overflow-hidden">
                      <div
                        className="h-full bg-blue-600 rounded-full transition-all duration-300"
                        style={{ width: `${task.progress}%` }}
                      />
                    </div>
                  </div>
                )}
              </div>
              <span className="text-gray-400 text-xl ml-2">›</span>
            </div>
          </MobileCard>
        ))}
      </div>
    </div>
  );
}
