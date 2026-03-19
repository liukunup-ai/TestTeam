
import { MobileCard } from '../components/MobileCard';

export function MobileSettings() {
  const settings = [
    { label: 'Notifications', value: 'Enabled', onClick: () => {} },
    { label: 'Theme', value: 'Light', onClick: () => {} },
    { label: 'Language', value: 'English', onClick: () => {} },
    { label: 'API Endpoint', value: 'Customize', onClick: () => {} },
  ];

  const account = [
    { label: 'Account', value: '', onClick: () => {} },
    { label: 'Help & Support', value: '', onClick: () => {} },
    { label: 'About', value: 'v1.0.0', onClick: () => {} },
  ];

  return (
    <div className="p-4 space-y-4">
      <MobileCard padding="none">
        <div className="divide-y divide-gray-100">
          {settings.map((item) => (
            <button
              key={item.label}
              onClick={item.onClick}
              className="flex items-center justify-between w-full p-4 text-left hover:bg-gray-50 transition-colors"
            >
              <span className="text-gray-700">{item.label}</span>
              <span className="text-gray-500 text-sm">{item.value}</span>
            </button>
          ))}
        </div>
      </MobileCard>

      <MobileCard padding="none">
        <div className="divide-y divide-gray-100">
          {account.map((item) => (
            <button
              key={item.label}
              onClick={item.onClick}
              className="flex items-center justify-between w-full p-4 text-left hover:bg-gray-50 transition-colors"
            >
              <span className="text-gray-700">{item.label}</span>
              <span className="text-gray-500 text-sm">{item.value}</span>
            </button>
          ))}
        </div>
      </MobileCard>

      <MobileCard>
        <button className="w-full py-2 text-center text-red-600 font-medium">
          Sign Out
        </button>
      </MobileCard>
    </div>
  );
}
