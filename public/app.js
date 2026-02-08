import {API} from "./services/API.js";
import HomePage from "./components/HomePage.js";
import './components/AnimatedLoading.js';
import MovieDetailsPage from "./components/MovieDetails.js";

window.addEventListener("DOMContentLoaded", () => {
   // document.querySelector("main").appendChild(new HomePage());
   // document.querySelector("main").appendChild(new MovieDetailsPage());
   
   const main = document.querySelector("main");
   main.innerHTML = ""; // Clear the main content
   main.appendChild(new HomePage()); // Show HomePage by default
});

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