import React from 'react';
import { useParams } from 'react-router-dom';
import { ChatContainer } from '../features/Chat/ChatContainer';
import { EChatType } from '../features/Chat/types';
export default function Chat() {
  let { id } = useParams();
  let type = EChatType.private;
  if (id && id.includes('group')) {
    type = EChatType.group;
    id = id.split('group')[1];
  }
  return React.createElement(ChatContainer, { id: Number(id), type: type });
}

