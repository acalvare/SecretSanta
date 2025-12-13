import { render, screen } from '@testing-library/react';
import { describe, it, expect } from 'vitest';
import EventTimeline from './EventTimeline';

describe('EventTimeline Component', () => {
    it('renders all three phases', () => {
        render(<EventTimeline status="DRAFT" />);
        expect(screen.getByText('Registration')).toBeInTheDocument();
        expect(screen.getByText('Matching & Gifting')).toBeInTheDocument();
        expect(screen.getByText('Voting & Results')).toBeInTheDocument();
    });

    it('marks Registration as active when status is DRAFT', () => {
        render(<EventTimeline status="DRAFT" />);
        const registrationStep = screen.getByText('Registration').closest('div');
        // We expect some visual indicator. Let's check for an active class or data attribute match
        // For TDD, let's look for a specific active styling class snippet like 'text-blue-600' or similar
        // Or simpler: We'll add data-testid="step-registration" and check active state there
    });

    // Let's rely on role="status" or simple text finding first.
    // Actually, checking for a specific class that signifies "Active" is common in CSS testing.
    // Let's assume we use 'text-blue-600' for active steps.

    it('highlight Registration for DRAFT status', () => {
        render(<EventTimeline status="DRAFT" />);
        const step = screen.getByText('Registration');
        // Since we haven't implemented it, this query might fail or the class check will fail
        expect(step.className).toContain('font-bold'); // Expecting active step to be bold
    });

    it('highlight Gifting for MATCHED status', () => {
        render(<EventTimeline status="MATCHED" />);
        const step = screen.getByText('Matching & Gifting');
        expect(step.className).toContain('font-bold');
    });

    it('highlight Voting for COMPLETED status', () => {
        render(<EventTimeline status="COMPLETED" />);
        const step = screen.getByText('Voting & Results');
        expect(step.className).toContain('font-bold');
    });

    it('provides descriptions on hover', () => {
        render(<EventTimeline status="DRAFT" />);
        const regStep = screen.getByText('Registration');
        // Check finding by title directly or checking attribute
        // The text element is inside the wrapper which has the title.
        // closest('div') returns the text element itself.
        // We want the parent wrapper.
        const wrapper = regStep.closest('[title]');
        expect(wrapper).toHaveAttribute('title', 'Invite friends and join the event.');
    });
});
