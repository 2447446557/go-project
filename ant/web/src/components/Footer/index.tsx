
import { GithubOutlined } from '@ant-design/icons';
import { DefaultFooter } from '@ant-design/pro-layout';
import React from 'react';

export default () => (
  <DefaultFooter
    copyright={`${new Date().getFullYear()} Shandong Baiqing`}
    links={[
      {
        key: 'Baiqing',
        title: <GithubOutlined />,
        href: 'https://www.baiqingenergy.com',
        blankTarget: true,
      },
    ]}
  />
);
