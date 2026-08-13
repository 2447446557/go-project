import { GithubOutlined } from '@ant-design/icons';
import { Button, notification, Tabs, Spin } from 'antd';
import React, { useState } from 'react';
import { history, Link, useIntl } from '@umijs/max';

import logo from '@/assets/sdbq-logo1.png';
import Footer from '@/components/Footer';
import { getUrlQuery } from '@/helpers';
import LoginMethodPassword from '@/pages/User/components/LoginMethodPassword';
import type { UserModule } from '@/pages/User/typing';
import { SelectLang } from '@@/plugin-locale/SelectLang';
import SystemConst from '@/constants';
import styles from './Login.less';

const Tab = Tabs.TabPane;

/**
 * Login Methods List
 */
const loginMethods: UserModule.LoginMethod[] = [LoginMethodPassword];

/**
 * User Login Page
 * @constructor
 */
const Page: React.FC = () => {
  const [loading, setLoading] = useState<boolean>(false);
  const [basis, setBasis] = useState<any>({});

  const { formatMessage } = useIntl();
  const [loginMethod, setLoginMethod] = useState(loginMethods[0]);

  const onTabChange = (activeKey: string) => {
    loginMethods.forEach((item, index) => {
      if (activeKey === item.id) setLoginMethod(loginMethods[index]);
    });
  };

  const onSubmit = () => {
    console.log("btn click")
    loginMethod.checkData().then((validate) => {
      if (validate) {
        loginMethod.submit(loginMethod.getData()).then((response) => {
          if (response.status) {
            notification.success({
              message: formatMessage({ id: 'component.status.success' }),
              description: response.message,
              duration: 1,
              onClose: () => {
                let redirect = getUrlQuery('redirect');
                if (redirect) {
                  redirect = decodeURIComponent(redirect);
                  if (redirect === '/user/logout') {
                    redirect = '/';
                  }
                } else {
                  redirect = '/';
                }
                history.replace(redirect);
              },
            });
          }
        });
      }
    });
  };

  const onKeyDown = (event: React.KeyboardEvent) => {
    if (event.key === 'Enter') {
      onSubmit();
    }
  };

  if (localStorage.getItem('token')) {
    history.replace('/');
    return null;
  }
  return (
    <Spin spinning={loading} delay={500}>
    <div className={styles.container}>
      <div className={styles.left}>
        <div className={styles.lang} data-lang="">
          {SelectLang && <SelectLang />}
        </div>
        <div className={styles.content}>
          <div className={styles.top}>
            <div className={styles.header}>
              <Link to="/">
                <img alt="logo" className={styles.logo} src={logo} />
              </Link>
            </div>
            <div className={styles.desc}>{basis.title || SystemConst.SYSTEM_NAME}</div>
            <div className={styles.main}>
            <Tabs activeKey={loginMethod.id} onChange={onTabChange} onKeyDown={onKeyDown} 
            items={loginMethods.map((item) => { return {
              label: item.name,
              key:item.id,
              children: item.render(),
            }})}
          />
                    <Button className={styles.submit} size="large" type="primary" onClick={onSubmit}>
            {formatMessage({ id: 'component.user.login' })}
          </Button>
            </div>
          </div>
        </div>
        {!basis.recommend ? (
          <div className={styles.bottom}>
            <div className={styles.view}>山东柏清能源科技有限公司</div>
            <div className={styles.url}>
            智慧能源管理  ●  降碳减排专家 
            </div>
          </div>
        ) : (
          <div style={{ height: '8%' }}></div>
        )}
      </div>
      <div className={styles.right}>
        <img
          src={basis.backgroud || require('/public/images/login.png')}
          style={{ width: '100%', height: '100%' }}
        />
        {basis.record && (
          <a
            href={'https://beian.miit.gov.cn/#/Integrated/index'}
            target="_blank"
            rel="noopener noreferrer"
            className={styles.records}
          >
            {basis.record}
          </a>
        )}
      </div>
    </div>
  </Spin>
  )
  return (
    <div className={styles.container}>
      <div className={styles.lang}>
        <div className={styles.github}>
          <a target="_blank" href="https://apisix.apache.org">
            <GithubOutlined />
          </a>
        </div>
        <SelectLang />
      </div>
      <div className={styles.content}>
        <div className={styles.top}>
          <div className={styles.header}>
            <Link to="/">
              <img alt="logo" className={styles.logo} src={logo} />
            </Link>
          </div>

        </div>
        <div className={styles.main}>
          <Tabs activeKey={loginMethod.id} onChange={onTabChange} onKeyDown={onKeyDown} 
            items={loginMethods.map((item) => { return {
              label: item.name,
              key:item.id,
              children: item.render(),
            }})}
          />
            
        

        </div>
      </div>
      <Footer />
    </div>
  );
};

export default Page;
