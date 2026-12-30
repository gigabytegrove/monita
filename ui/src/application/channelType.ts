import {IApplication} from '../types';

export const isChatChannel = (app: IApplication): boolean =>
    app.channelType === 'chat' || (app.channelType == null && Boolean(app.allowMemberPost));
