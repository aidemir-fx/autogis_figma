import React, { useEffect, useState } from 'react';
import { Badge, IconButton, Menu, MenuItem, Typography, Box, Divider, Button } from '@mui/material';
import NotificationsIcon from '@mui/icons-material/Notifications';
import NotificationsNoneRoundedIcon from '@mui/icons-material/NotificationsNoneRounded';
import DeleteIcon from '@mui/icons-material/Delete';
import { toast } from 'react-toastify';
import { http } from '@common/lib/http';

interface Notification {
    id: number;
    message: string;
    target_role: string;
    created_at: string;
}

function getReadNotificationsStorageKey() {
    if (typeof window === "undefined") return "autogis.read_notifications.v1";

    try {
        const storedUser = JSON.parse(localStorage.getItem("user") || "null");
        return `autogis.read_notifications.v1.${storedUser?.id || "anonymous"}`;
    } catch {
        return "autogis.read_notifications.v1.anonymous";
    }
}

function readStoredNotificationIds() {
    if (typeof window === "undefined") return [];

    try {
        const stored = JSON.parse(localStorage.getItem(getReadNotificationsStorageKey()) || "[]");
        return Array.isArray(stored)
            ? stored.filter((id): id is number => typeof id === "number")
            : [];
    } catch {
        return [];
    }
}

export const NotificationBell: React.FC<{ isAdmin?: boolean; compact?: boolean }> = ({ isAdmin = false, compact = false }) => {
    const [notifications, setNotifications] = useState<Notification[]>([]);
    const [readNotificationIds, setReadNotificationIds] = useState<number[]>(readStoredNotificationIds);
    const [anchorEl, setAnchorEl] = useState<null | HTMLElement>(null);
    const open = Boolean(anchorEl);
    const unreadCount = notifications.reduce(
        (count, notification) => readNotificationIds.includes(notification.id) ? count : count + 1,
        0,
    );

    const fetchNotifications = async () => {
        try {
            const role = isAdmin ? 'admin_all' : 'all';
            const { data } = await http.get<Notification[]>('/notifications', {
                params: { role },
            });
            setNotifications(data);
        } catch (error) {
            console.error("Failed to fetch notifications", error);
        }
    };

    useEffect(() => {
        fetchNotifications();
        const intervalId = setInterval(fetchNotifications, 20000);
        return () => clearInterval(intervalId);
    }, [isAdmin]);

    const handleClick = (event: React.MouseEvent<HTMLElement>) => {
        if (notifications.length > 0) {
            setReadNotificationIds((current) => {
                const next = Array.from(new Set([
                    ...current,
                    ...notifications.map((notification) => notification.id),
                ])).slice(-500);
                localStorage.setItem(getReadNotificationsStorageKey(), JSON.stringify(next));
                return next;
            });
        }
        setAnchorEl(event.currentTarget);
    };

    const handleClose = () => {
        setAnchorEl(null);
    };

    const handleDelete = async (id: number, e: React.MouseEvent) => {
        e.stopPropagation();
        try {
            await http.delete(`/notifications/${id}`);
            setNotifications(prev => prev.filter(n => n.id !== id));
            toast.success('Уведомление удалено');
        } catch (err) {
            console.error(err);
        }
    };

    const handleClearAll = async (e: React.MouseEvent) => {
        e.stopPropagation();
        try {
            await http.delete('/notifications');
            setNotifications([]);
            toast.success('Все уведомления очищены');
        } catch (err) {
            console.error(err);
        }
    };

    return (
        <>
            <IconButton
                color="inherit"
                onClick={handleClick}
                aria-label="Уведомления"
                sx={{ mr: 0, width: 40, height: 40, color: compact ? "#8492a5" : "#334155", ...(compact && { bgcolor: "#f4f4f4", borderRadius: "8px" }) }}
            >
                <Badge
                    badgeContent={unreadCount}
                    color="error"
                    variant={compact ? "dot" : "standard"}
                    invisible={unreadCount === 0}
                >
                    {compact ? <NotificationsNoneRoundedIcon fontSize="small" /> : <NotificationsIcon />}
                </Badge>
            </IconButton>
            <Menu
                anchorEl={anchorEl}
                open={open}
                onClose={handleClose}
                disableScrollLock
                PaperProps={{
                    sx: { width: 350, maxWidth: "calc(100vw - 32px)", maxHeight: 400 }
                }}
            >
                <Box sx={{ p: 2, display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                    <Typography variant="h6">Уведомления</Typography>
                    {isAdmin && notifications.length > 0 && (
                        <Button size="small" color="error" onClick={handleClearAll}>
                            Очистить все
                        </Button>
                    )}
                </Box>
                <Divider />
                {notifications.length === 0 ? (
                    <MenuItem disabled>Нет новых уведомлений</MenuItem>
                ) : (
                    notifications.map((n) => (
                        <MenuItem key={n.id} sx={{ display: 'flex', flexDirection: 'column', alignItems: 'flex-start', whiteSpace: 'normal', py: 1 }}>
                            <Box sx={{ display: 'flex', justifyContent: 'space-between', width: '100%', alignItems: 'flex-start' }}>
                                <Typography variant="body2" sx={{ fontWeight: 'bold' }}>
                                    {n.message}
                                </Typography>
                                {isAdmin && (
                                    <IconButton size="small" color="error" onClick={(e) => handleDelete(n.id, e)} sx={{ ml: 1, mt: -0.5 }}>
                                        <DeleteIcon fontSize="small" />
                                    </IconButton>
                                )}
                            </Box>
                            <Typography variant="caption" color="text.secondary" sx={{ mt: 0.5 }}>
                                {new Date(n.created_at).toLocaleString('ru-RU')} • Для: {n.target_role === 'all' ? 'Всех' : n.target_role}
                            </Typography>
                        </MenuItem>
                    ))
                )}
            </Menu>
        </>
    );
};
