import React from 'react';
import CloudOutlined from '@mui/icons-material/CloudOutlined';
import DnsOutlined from '@mui/icons-material/DnsOutlined';
import ExtensionOutlined from '@mui/icons-material/ExtensionOutlined';
import Inventory2Outlined from '@mui/icons-material/Inventory2Outlined';
import MonitorHeartOutlined from '@mui/icons-material/MonitorHeartOutlined';
import VerifiedUserOutlined from '@mui/icons-material/VerifiedUserOutlined';
import WarehouseOutlined from '@mui/icons-material/WarehouseOutlined';
import {IPlugin} from '../types';

const icons: Record<string, React.ElementType> = {
    uptime: MonitorHeartOutlined,
    certificates: VerifiedUserOutlined,
    docker: Inventory2Outlined,
    weatherwire: CloudOutlined,
    agcm: DnsOutlined,
    repodepot: WarehouseOutlined,
};

export const pluginIcon = (plugin: IPlugin): React.ElementType =>
    icons[plugin.modulePath.split('/').pop() || ''] || ExtensionOutlined;
