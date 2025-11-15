import http from "../http"

class queueService {
    getQueue() {
        return http.get(`/queue`)
    }
    
    getQueueIncr() {
        return http.get(`/queue/increase`)
    }

    resetQueue() {
        return http.delete("/queue/reset");
    }
}

export default new queueService();