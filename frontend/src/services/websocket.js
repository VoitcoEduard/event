import { API_BASE_URL, getUserId, getParticipantSecret, applyRestoredIdentity } from '../utils'
import { claimParticipantRelink } from './participantRecovery'
import { signalQueue } from '../utils/signalQueue'

class QuizWebSocket {
    constructor() {
        this.socket = null
        this.handlers = new Map()
        this.isConnected = false
        this.reconnectAttempts = 0
        this.reconnectTimer = null
        this.moduleId = null
        this.nickname = null
        this.userId = null
        this.isHost = false
        this.isProjector = false
        this.eventId = null
        this.joinDescriptor = null
        this.intentionalDisconnect = false
        this.claimingRelink = false
        this.failedRelinkIds = new Set()
		if (typeof window !== 'undefined' && window.addEventListener) {
			window.addEventListener('online', () => {
				if (this.intentionalDisconnect || this.isConnected || !this.moduleId) return
				clearTimeout(this.reconnectTimer)
				this.reconnectTimer = null
				this.connect(this.moduleId, this.nickname, this.isHost, this.isProjector, this.eventId, this.joinDescriptor)
			})
		}
    }

    connect(moduleId = null, nickname = null, isHost = false, isProjector = false, eventId = null, joinDescriptor = null) {
		if (this.moduleId && this.moduleId !== moduleId) signalQueue.clear()
        clearTimeout(this.reconnectTimer)
        this.reconnectTimer = null
        signalQueue.onDisconnect()
        this.moduleId = moduleId
        this.nickname = nickname
        this.isHost = isHost
        this.isProjector = isProjector
        this.eventId = eventId
        this.joinDescriptor = joinDescriptor
        this.intentionalDisconnect = false
        this.userId = getUserId()

        let protocol, host
        if (API_BASE_URL) {
            const apiUrl = new URL(API_BASE_URL)
            protocol = apiUrl.protocol === 'https:' ? 'wss:' : 'ws:'
            host = apiUrl.host
        } else {
            protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
            host = window.location.host
        }
        const wsUrl = `${protocol}//${host}/ws`

		const previousSocket = this.socket
		this.socket = null
		if (previousSocket) previousSocket.close()

        const socket = new WebSocket(wsUrl)
        this.socket = socket

        socket.onopen = () => {
            if (this.socket !== socket) return
            this.isConnected = true
            this.reconnectAttempts = 0
            signalQueue.setSender((signal) => {
                this.send('player:signal', signal)
            })

            let type
            if (this.isProjector) {
                type = 'projector:join'
            } else if (this.isHost) {
                type = 'host:join'
            } else {
                type = 'player:join'
            }

            const payload = { moduleId: this.moduleId }
            if (this.eventId) {
                payload.eventId = this.eventId
            }
            if (!this.joinDescriptor && !this.isHost && !this.isProjector) {
                payload.nickname = this.nickname
                payload.userId = this.userId
				if (this.eventId) payload.participantSecret = getParticipantSecret(this.eventId)
            }

            this.send(this.joinDescriptor?.type || type, this.joinDescriptor?.payload || payload)
            if (!this.joinDescriptor && !this.isHost && !this.isProjector) signalQueue.onReconnect()
            this.dispatch('open')
        }

        socket.onmessage = (event) => {
            if (this.socket !== socket) return
            const messages = event.data.split('\n').filter(msg => msg.trim())
            messages.forEach(messageStr => {
                try {
                    const message = JSON.parse(messageStr)
					if (message.type === 'answer:ack' && message.payload?.submissionId) {
						signalQueue.settle(message.payload.submissionId)
					}
					if (
						message.type === 'participant:relink' &&
						!this.isHost &&
						!this.isProjector &&
						this.eventId &&
						message.payload?.fromUserId === this.userId &&
						message.payload?.relinkId &&
						!this.claimingRelink &&
						!this.failedRelinkIds.has(message.payload.relinkId)
					) {
						void this.handleParticipantRelink(message.payload)
					}
                    this.dispatch(message.type, message.payload)
                } catch (e) {
                    console.error('Error parsing WS message:', e, 'Raw:', messageStr)
                }
            })
        }

        socket.onclose = (event) => {
            if (this.socket !== socket) return
            this.isConnected = false
            signalQueue.onDisconnect()
			if (event.code === 1008) {
				this.intentionalDisconnect = true
				signalQueue.clear()
				this.dispatch('auth:required')
				window.location.assign('/login')
				return
			}

            if (!this.intentionalDisconnect) {
				const delay = Math.min(1000 * Math.pow(2, Math.min(this.reconnectAttempts, 4)), 5000) * (0.8 + Math.random() * 0.4)
                this.reconnectTimer = setTimeout(() => {
                    this.reconnectTimer = null
                    if (this.intentionalDisconnect || this.socket !== socket) return
                    this.reconnectAttempts++
                    this.connect(this.moduleId, this.nickname, this.isHost, this.isProjector, this.eventId, this.joinDescriptor)
                }, delay)
            }

            this.dispatch('disconnect')
        }

        socket.onerror = (error) => {
            if (this.socket !== socket) return
            console.error('WebSocket Error:', error)
        }
    }

    async handleParticipantRelink(payload) {
        if (this.claimingRelink || !this.eventId || !this.userId || !payload?.relinkId) return
        if (this.failedRelinkIds.has(payload.relinkId)) return
        this.claimingRelink = true
        const fromId = this.userId
        const fromSecret = getParticipantSecret(this.eventId)
        try {
            const result = await claimParticipantRelink(this.eventId, fromId, fromSecret, payload.relinkId)
            const participant = result?.participant
            if (!participant?.id || !participant?.joinSecret) return
            applyRestoredIdentity({
                eventId: this.eventId,
                userId: participant.id,
                joinSecret: participant.joinSecret,
                displayName: participant.displayName,
            })
            const nextNickname = participant.displayName || this.nickname
            const isSimpleQuiz = this.joinDescriptor?.type === 'simple:player_join'
            if (isSimpleQuiz) {
                this.joinDescriptor = null
                this.disconnect()
                this.dispatch('participant:relinked', {
                    eventId: this.eventId,
                    participantId: participant.id,
                    displayName: nextNickname,
                })
                return
            }
            this.dispatch('participant:relinked', {
                eventId: this.eventId,
                participantId: participant.id,
                displayName: nextNickname,
            })
            if (!this.intentionalDisconnect && this.moduleId) {
                this.connect(this.moduleId, nextNickname, false, false, this.eventId, this.joinDescriptor)
            }
        } catch (err) {
            if (err?.status === 403 || err?.status === 404) {
                this.failedRelinkIds.add(payload.relinkId)
            }
            console.error('Participant relink claim failed:', err)
        } finally {
            this.claimingRelink = false
        }
    }

    send(type, payload) {
        if (this.socket && this.socket.readyState === WebSocket.OPEN) {
            this.socket.send(JSON.stringify({ type, payload }))
        } else {
            console.warn('WebSocket not connected, cannot send:', type)
        }
    }

    on(type, handler) {
        if (!this.handlers.has(type)) {
            this.handlers.set(type, [])
        }
        this.handlers.get(type).push(handler)
    }

    off(type, handler) {
        if (!this.handlers.has(type)) return
        const handlers = this.handlers.get(type)
        if (!handlers) return
        const index = handlers.indexOf(handler)
        if (index !== -1) {
            handlers.splice(index, 1)
        }
    }

    dispatch(type, payload) {
        if (this.handlers.has(type)) {
            this.handlers.get(type).forEach(handler => handler(payload))
        }
    }

    disconnect() {
        this.intentionalDisconnect = true
        this.reconnectAttempts = 0
        clearTimeout(this.reconnectTimer)
        this.reconnectTimer = null
        this.isConnected = false
        signalQueue.onDisconnect()
        signalQueue.clear()
        if (this.socket) {
            this.socket.close()
            this.socket = null
        }
    }

    clearHandlers() {
        this.handlers.clear()
    }
}

export const quizWS = new QuizWebSocket()
