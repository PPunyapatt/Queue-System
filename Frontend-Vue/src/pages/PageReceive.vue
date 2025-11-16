<template>
    <TopBar title="IT 05-1" />
    <v-container class="fill-height d-flex flex-column justify-center align-center">
        <v-btn 
            color="primary" 
            class="btn-recieve"
            @click="router.push('/it05-2')">
            <h1>
                รับบัตรคิว
            </h1>
        </v-btn>
        <v-btn 
            class="btn-clear"
            color="#8f8f8f"
            @click="router.push('/it05-3')"
        >
            ล้างคิว
        </v-btn>
    </v-container>
</template>


<script setup>
import { useRouter } from 'vue-router'
import TopBar from '../components/TopBar.vue'
const router = useRouter()


</script>


<style scoped>
.fill-height {
    height: 100vh;
    margin-top: 15vh;
}

h1 {
  font-weight: 500;
  /* font-size: 5rem; */
  font-size: 4vw;
  position: relative;
  /* top: -10px; */
}

.btn-recieve {
    border-radius: 20px;
    width: 30vw;
    height: 30vh !important;
}

.btn-clear {
    margin-top: 25%;
    color: white !important;
    font-size: 1.3rem;
    width: 300px;
}

/* .v-app-bar-title {
  text-align: center;
  width: 100%;
} */

</style>