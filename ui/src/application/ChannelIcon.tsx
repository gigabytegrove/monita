import React from 'react';
import {Avatar, Box} from '@mui/material';
import CampaignOutlined from '@mui/icons-material/CampaignOutlined';
import ChatBubbleOutline from '@mui/icons-material/ChatBubbleOutlineOutlined';
import NotificationsNone from '@mui/icons-material/NotificationsNone';
import * as config from '../config';
import {IApplication} from '../types';
import {isChatChannel} from './channelType';

/** True until someone uploads a picture for the channel. */
export const usesDefaultImage = (image?: string) => !image || image.endsWith('defaultapp.png');

interface Props {
    app: Pick<IApplication, 'image' | 'channelType' | 'allowMemberPost' | 'autoAssign'>;
    size?: number;
    /** Puts the symbol on a tinted tile, for lists and headers. */
    tile?: boolean;
}

/** The channel's own picture, or a symbol for the kind of channel it is. */
const ChannelIcon = ({app, size = 22, tile}: Props) => {
    if (!usesDefaultImage(app.image)) {
        return (
            <Avatar
                src={config.get('url') + app.image}
                variant="rounded"
                alt=""
                sx={{
                    width: size,
                    height: size,
                    flexShrink: 0,
                    borderRadius: tile ? '14px' : size / 24,
                }}
            />
        );
    }
    const Icon = isChatChannel(app)
        ? ChatBubbleOutline
        : app.autoAssign
          ? CampaignOutlined
          : NotificationsNone;
    if (!tile) return <Icon sx={{fontSize: size, color: 'primary.main'}} />;
    return (
        <Box
            className="channel-symbol"
            sx={{
                width: size,
                height: size,
                flexShrink: 0,
                display: 'grid',
                placeItems: 'center',
                borderRadius: '14px',
                color: 'primary.main',
                bgcolor: (theme) => theme.monita.attention,
            }}>
            <Icon sx={{fontSize: size * 0.55}} />
        </Box>
    );
};

export default ChannelIcon;
