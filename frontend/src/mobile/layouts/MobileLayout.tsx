import { Outlet } from 'react-router-dom';
import { MobileNav } from '../components/MobileNav';
import { MobileHeader } from '../components/MobileHeader';

export function MobileLayout() {
  return (
    <div className="flex flex-col h-screen bg-gray-50 md:hidden">
      <MobileHeader />
      <main className="flex-1 overflow-auto pb-20">
        <Outlet />
      </main>
      <MobileNav />
    </div>
  );
}
