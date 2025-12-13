let googleMapsPromise = null;

export function loadGoogleMaps() {
    if (window.google && window.google.maps) {
        return Promise.resolve(window.google.maps);
    }

    if (googleMapsPromise) {
        return googleMapsPromise;
    }

    googleMapsPromise = new Promise((resolve, reject) => {
        const apiKey = import.meta.env.VITE_GOOGLE_MAPS_API_KEY;
        if (!apiKey) {
            reject(new Error("Google Maps API key is missing. Please set VITE_GOOGLE_MAPS_API_KEY."));
            return;
        }

        const script = document.createElement('script');
        script.src = `https://maps.googleapis.com/maps/api/js?key=${apiKey}&libraries=places&loading=async`;
        script.async = true;
        script.defer = true;

        script.onload = () => {
            if (window.google && window.google.maps) {
                resolve(window.google.maps);
            } else {
                reject(new Error("Google Maps SDK loaded but window.google.maps is undefined"));
            }
        };

        script.onerror = (err) => {
            reject(new Error("Failed to load Google Maps script: " + err));
        };

        document.head.appendChild(script);
    });

    return googleMapsPromise;
}
