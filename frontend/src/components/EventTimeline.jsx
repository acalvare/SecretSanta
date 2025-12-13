import React from 'react';

const EventTimeline = ({ status }) => {
    const steps = [
        { label: 'Registration', description: 'Invite friends and join the event.', isActive: (s) => ['DRAFT', 'REGISTRATION'].includes(s) },
        { label: 'Matching & Gifting', description: 'Secret Santas have been assigned! Exchange gifts.', isActive: (s) => s === 'MATCHED' },
        { label: 'Voting & Results', description: 'Vote for the best gift and guess who your Santa was.', isActive: (s) => ['VOTING', 'COMPLETED'].includes(s) },
    ];

    return (
        <div className="flex justify-between items-center w-full max-w-2xl mx-auto my-6 px-4">
            {steps.map((step, index) => {
                const active = step.isActive(status);
                return (
                    <div key={index} className="flex flex-col items-center flex-1">
                        <div className="relative flex flex-col items-center w-full group cursor-default">
                            <div className={`text-sm md:text-base mb-2 font-medium transition-colors duration-300 ${active ? 'text-blue-600 font-bold' : 'text-gray-500'}`}>
                                {step.label}
                            </div>
                            {/* Visual Dot */}
                            <div className={`w-3 h-3 rounded-full z-10 transition-colors duration-300 ${active ? 'bg-blue-600 ring-2 ring-blue-100' : 'bg-gray-300'}`}></div>

                            {/* Connector Line (except for last item) */}
                            {index < steps.length - 1 && (
                                <div className={`absolute top-[1.6rem] left-1/2 w-full h-0.5 -z-0 transition-colors duration-300 ${active ? 'bg-blue-600' : 'bg-gray-300'}`}></div>
                            )}

                            {/* Custom Tooltip */}
                            <div className="absolute top-10 flex flex-col items-center hidden group-hover:flex z-20 w-48 pointer-events-none transition-opacity duration-200 opacity-0 group-hover:opacity-100">
                                <div className="w-3 h-3 -mb-2 rotate-45 bg-gray-900"></div>
                                <div className="relative z-10 p-2 text-xs leading-none text-white whitespace-normal bg-gray-900 shadow-lg rounded-md text-center">
                                    {step.description}
                                </div>
                            </div>
                        </div>
                    </div>
                );
            })}
        </div>
    );
};

export default EventTimeline;
