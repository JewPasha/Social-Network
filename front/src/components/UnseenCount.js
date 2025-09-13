import { useState } from 'react';
import { notificationsStore } from '../features/Notifications/store';

export const UnseenCount = () => {
  const notifs = notificationsStore.getState().unseen;
  const [unseen, setUnseen] = useState(0);

  const unsub = notificationsStore.subscribe(
    (state) => state.unseen,
    (notifs) => {
      console.log(window.location.href);
      setUnseen(notifs);
    }
  );
  return (
    <div>
      {unseen > 0 ? (
        <div><span className="badge bg-danger">{unseen}</span> Notifications</div>
        
      ) : (
        'Notifications'
      )}
    </div>
  );
};
