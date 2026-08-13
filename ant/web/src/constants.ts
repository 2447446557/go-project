
export const codeMessage = {
  200: '服务器成功返回请求的数据。',
  201: '新建或修改数据成功。',
  202: '一个请求已经进入后台排队（异步任务）。',
  204: '删除数据成功。',
  400: '发出的请求有错误，服务器没有进行新建或修改数据的操作。',
  401: '用户没有权限（令牌、用户名、密码错误）。',
  403: '用户得到授权，但是访问是被禁止的。',
  404: '发出的请求针对的是不存在的记录，服务器没有进行操作。',
  406: '请求的格式不可得。',
  410: '请求的资源被永久删除，且不会再得到的。',
  422: '当创建一个对象时，发生一个验证错误。',
  500: '服务器发生错误，请检查服务器。',
  502: '网关错误。',
  503: '服务不可用，服务器暂时过载或维护。',
  504: '网关超时。',
};

export const DEFAULT_GLOBAL_RULE_ID = '1';

export const DELETE_FIELDS = ['id', 'create_time', 'update_time'];

export const DEFAULT_NAME = 'sdbq';

class SystemConst {
  static API_BASE = 'api';

  static SYSTEM_NAME = 'Ant Dashboard';

  static LOGIN = 'LOGIN-STATUS';

  static DOC_URL = 'http://doc.jetlinks.cn';

  static BASE_CURD_MODAL_VISIBLE = 'BASE_CURD_MODAL_VISIBLE';

  static BASE_CURD_CURRENT = 'BASE_CURD_CURRENT';

  static BASE_CURD_MODEL = 'BASE_CURD_MODEL';

  static BASE_UPDATE_DATA = 'BASE_UPDATE_DATA';

  static GLOBAL_WEBSOCKET = 'GLOBAL-WEBSOCKET';

  static BIND_USER_STATE = 'false';

  static REFRESH_METADATA = 'refresh_metadata';

  static REFRESH_METADATA_TABLE = 'refresh_metadata_table';

  static GET_METADATA = 'get_metadata';

  static REFRESH_DEVICE = 'refresh_device';

  static AMAP_KEY = 'amap_key';

  static Version_Code = 'version_code';
}

export default SystemConst;