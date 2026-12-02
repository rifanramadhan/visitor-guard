import { createBrowserRouter, Navigate } from 'react-router'
import { RouterProvider } from 'react-router/dom'
import { AuditPage } from '../features/audit/AuditPage'
import { LoginPage } from '../features/auth/LoginPage'
import { DashboardPage } from '../features/dashboard/DashboardPage'
import { RolesPage } from '../features/roles/RolesPage'
import { ScanPage } from '../features/scan/ScanPage'
import { UsersPage } from '../features/users/UsersPage'
import { VisitorsPage } from '../features/visitors/VisitorsPage'
import { AppShell } from './AppShell'
import { AuthProvider } from './AuthProvider'
import { Require } from './Require'

const router = createBrowserRouter([
  { path: '/login', element: <LoginPage /> },
  {
    element: <AppShell />,
    children: [
      { path: '/', element: <Require permission="dashboard:view" children={<DashboardPage />} /> },
      { path: '/tamu', element: <Require permission="visitor:view" children={<VisitorsPage />} /> },
      { path: '/scan', element: <Require permission="scan:create" children={<ScanPage />} /> },
      { path: '/pengguna', element: <Require permission="user:view" children={<UsersPage />} /> },
      { path: '/role', element: <Require permission="role:view" children={<RolesPage />} /> },
      { path: '/audit', element: <Require permission="audit:view" children={<AuditPage />} /> },
    ],
  },
  { path: '*', element: <Navigate to="/" replace /> },
])

export function App() {
  return (
    <AuthProvider>
      <RouterProvider router={router} />
    </AuthProvider>
  )
}
