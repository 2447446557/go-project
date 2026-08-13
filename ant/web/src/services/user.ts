
import logo from '@/assets/sdbq-logo1.png';

export async function queryCurrent(): Promise<API.CurrentUser> {
  return Promise.resolve({
    name: 'APISIX User',
    avatar: logo,
    userid: '00000001',
    access: 'admin',
  });
}
