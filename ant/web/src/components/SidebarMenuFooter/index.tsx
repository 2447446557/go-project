
import React from 'react';

export default (props) => {
    if (props?.collapsed) return undefined;
    return (
      <div
        style={{
          textAlign: 'center',
          paddingBlockStart: 12,
        }}
      >
        <div>© 2023 Shandong Baiqing</div>
        <div>v1.0</div>
      </div>
    );
  };
