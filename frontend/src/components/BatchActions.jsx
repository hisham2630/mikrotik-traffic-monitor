import React from 'react';
import { Button, Popconfirm, Space } from 'antd';

export default function BatchActions({ selectedCount, busy, onAction }) {
  const none = selectedCount === 0 || busy;
  return (
    <Space size={4}>
      <Button size="small" disabled={none} onClick={() => onAction('enable')}>
        Enable
      </Button>
      <Button size="small" disabled={none} onClick={() => onAction('disable')}>
        Disable
      </Button>
      <Popconfirm
        title={`Delete ${selectedCount} selected?`}
        okText="Delete"
        okButtonProps={{ danger: true }}
        disabled={none}
        onConfirm={() => onAction('delete')}
      >
        <Button size="small" danger disabled={none}>
          Delete
        </Button>
      </Popconfirm>
      {selectedCount > 0 && (
        <span style={{ fontSize: 11, color: '#8c8c8c' }}>{selectedCount} selected</span>
      )}
    </Space>
  );
}
