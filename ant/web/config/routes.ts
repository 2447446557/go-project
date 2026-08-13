
const routes = [
  {
    path: '/',
    component: './Dashboard',
  },
  {
    path: '/dashboard',
    component: './Dashboard',
  },
  {
    path: '/serverinfo',
    component: './ServerInfo',
  },
  {
    path: '/routes/list',
    component: './Route/List',
  },
  
  {
    path: '/user/login',
    component: './User/Login',
    layout: false,
  },
  {
    path: '/user/logout',
    component: './User/Logout',
    layout: false,
  },
  {
    component: './404',
  },
];

export default routes;
