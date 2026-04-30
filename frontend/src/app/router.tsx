import { createBrowserRouter } from 'react-router-dom'

import { DashboardPage } from '../features/dashboard/DashboardPage'

export const router = createBrowserRouter([
  {
    path: '/',
    element: <DashboardPage />,
  },
  {
    path: '/incidents/:incidentId',
    element: <DashboardPage />,
  },
])
