import {API} from "./services/API.js";
import HomePage from "./components/HomePage.js";
//window is the global object in browsers, 
// and we can attach properties to it that will be accessible globally. 
// Here, we are attaching an object called 'app' to the window, 
// which contains a method called 'search'. 
// This method is designed to handle search functionality
//  when a search event occurs (like submitting a search form).
window.app = { 
    search: (event) => {
        event.preventDefault();
        const keywords = document.querySelector("input[type=search]").value;
        
    },    
}
// The 'DOMContentLoaded' event is fired when the initial HTML document 
// has been completely loaded and parsed,
window.addEventListener("DOMContentLoaded", () => {

})