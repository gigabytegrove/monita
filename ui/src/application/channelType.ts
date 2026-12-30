import {IApplication} from '../types';

export const isChatChannel = (
    app: Pick<IApplication, 'channelType' | 'allowMemberPost'>
): boolean =>
    app.channelType === 'chat' || (app.channelType == null && Boolean(app.allowMemberPost));
