-- name: CreateUserSignature :one
WITH deactivated AS (
    UPDATE user_signatures
        SET status = 'INACTIVE'
        WHERE user_id = $1 AND status = 'ACTIVE'
)
INSERT INTO user_signatures (
    user_id,
    file_name,
    status
)
VALUES (
           $1, $2, COALESCE($3, 'ACTIVE')
       )
ON CONFLICT (file_name) DO UPDATE
    SET
        status = EXCLUDED.status,
        updated_at = CURRENT_TIMESTAMP
RETURNING *;


-- name: FindActiveSignaturesByUserId :one
SELECT
    id,
    user_id,
    file_name,
    status,
    created_at,
    updated_at
FROM user_signatures
WHERE user_id = $1
  AND status = 'ACTIVE' limit 1;


insert into docfy.templates (id, template_name, ref_number, file_name, page_settings, sample_json_data, updated_at, folder_name, created_at, deleted_at)
values  ('a736de34-b663-41c2-b5c7-98921237ad82', 'REGISTRATION_SECTIONS', 'D13108111-0110', '3d60db97-0e10-4c8e-a425-a24d6ad1c432', '{"pageSize": "A4", "marginTop": 15, "marginLeft": 15, "marginRight": 15, "orientation": "portrait", "marginBottom": 15}', '{}', '2026-01-13 08:55:18.271282 +00:00', '', '2026-01-13 08:50:01.409678 +00:00', null),
        ('803895fa-a758-4dec-993b-3410a4d50927', 'ANNUAL_COMPLIANCE_REPORT_TEST', 'D153408112-0611', '25b5bceb-999c-40db-a8fe-0686ef697389', '{"pageSize": "A4", "marginTop": 15, "marginLeft": 15, "marginRight": 15, "orientation": "portrait", "marginBottom": 15}', '{
  "Audits": {
    "List": [
      {
        "Category": "Internal",
        "Count": "1",
        "ImplementationPct": "70%",
        "Type": "Internal Audit"
      },
      {
        "Category": "External/independent, including one from PDPO",
        "Count": "2",
        "ImplementationPct": "72%",
        "Type": "External/independent"
      }
    ]
  },
  "Breaches": {
    "AmountLost": "2000000/=",
    "List": [
      {
        "Count": "10",
        "Status": "• 8 – Resolved\n• 2 – Under investigation",
        "Type": "Data Breach",
        "Year": "2022"
      }
    ],
    "RecordsLost": "32",
    "Summary": "phishing attacks"
  },
  "Complaints": {
    "List": [
      {
        "Count": "50",
        "Nature": "Data Breach",
        "Pending": "20",
        "Status": "• 40 – Resolved\n• 10 – Pending resolution"
      }
    ],
    "Number": "Thirty (30)",
    "PercentageResolved": "96%",
    "Summary": "in relation to clients requesting for options on how to unsubscribe from the organisation’s marketing messages."
  },
  "Conclusion": {
    "Text": "Key challenges include limited awareness among third-party agents and delays in policy review cycles. The organization plans to automate training tracking and conduct bi-annual DPIAs for high-risk processing activities."
  },
  "DPIA": {
    "List": [
      {
        "Activity": "Deployment of CCTV cameras",
        "DateConcluded": "3rd January 2022"
      },
      {
        "Activity": "Processing of location data on a large scale via mobile app",
        "DateConcluded": "28th November 2021"
      }
    ]
  },
  "Declaration": {
    "Name": "Jane Mukasa",
    "SubmissionDate": "15th July 2023",
    "Title": "Data Protection Officer"
  },
  "FinancialYearEnd": "2023",
  "Introduction": {
    "Overview": "XYZ Uganda Limited operates in the financial technology sector, providing mobile money and digital payment solutions across East Africa. During the reporting period, the organization implemented a revised Data Protection Policy, conducted staff training, and appointed a dedicated Data Protection Officer to enhance compliance with the Data Protection and Privacy Act."
  },
  "Leadership": {
    "DPOAppraisalCoversReg47": "Yes, the most recent performance appraisal (March 2023) evaluated the DPO’s execution of all regulatory duties.",
    "HasDPOJobDescription": "Yes, the DPO has a job description that explicitly addresses responsibilities under Regulation 47(3), including conducting audits, maintaining ROPA, and advising on compliance.",
    "Positions": [
      "Legal Officer",
      "Risk Analyst",
      "Internal Auditor"
    ],
    "ReportsTo": "Director Audit and Assurance.",
    "TeamNumber": "three members"
  },
  "Organization": {
    "LogoText": "XYZ UGANDA LIMITED",
    "Name": "XYZ Uganda Limited"
  },
  "Policies": {
    "Intro": "XYZ Uganda Limited’s management approved the following notices/statements/disclosures, policies and procedures which are available to all staff in the policies and procedures section of the shared folder on the intranet and data subjects for notices/statements/disclosures.",
    "List": [
      {
        "ApprovalDate": "10th April 2021",
        "Policy": "Policy 1",
        "ReviewDate": "9th January 2023",
        "Title": "Data Protection and Privacy Notice",
        "TrainingsConducted": "5"
      },
      {
        "ApprovalDate": "27th May 2023",
        "Policy": "Policy 2",
        "ReviewDate": "Not applicable",
        "Title": "Data Protection and Privacy Policy",
        "TrainingsConducted": "10"
      },
      {
        "ApprovalDate": "3rd June 2021",
        "Policy": "Policy 3",
        "ReviewDate": "4th May 2023",
        "Title": "Information Security Policy",
        "TrainingsConducted": "8"
      },
      {
        "ApprovalDate": "12th July 2022",
        "Policy": "Policy 4",
        "ReviewDate": "Not applicable",
        "Title": "Records Management",
        "TrainingsConducted": "8"
      }
    ]
  },
  "Registration": {
    "Changes": [
      "The organisation has a new physical address located at Lugogo Bypass, Kampala Uganda.",
      "The organisation’s nature of business was expanded to include cross-border data processing for remittance services."
    ],
    "HasChanges": true,
    "RenewalStatus": {
      "Date": "12th July 2022",
      "DateOfRenewal": "30th July 2026",
      "OrganizationName": "XYZ Uganda Limited",
      "RegistrationNumber": "PDPO202111-0001",
      "Roles": [
        "data collector",
        "data processor",
        "data controller"
      ]
    }
  },
  "ReportSubmissionMonth": "July",
  "Training": {
    "DPOTrainings": [
      {
        "ConductedBy": "Privacy Consultants",
        "Date": "2nd October 2022",
        "Title": "Demystifying data mapping: Why it matters and how to do it well"
      }
    ],
    "InternationalPrivacyDay": "The organization commemorated International Data Privacy Day with a staff workshop, social media campaign, and distribution of privacy tip sheets to customers. Photographic evidence is attached in the annex.",
    "StaffTrainings": [
      {
        "Completed": "5",
        "Department": "Human Resources",
        "TotalStaff": "10"
      }
    ],
    "ThirdPartyTrainings": [
      {
        "Completed": "500",
        "Name": "Mobile Money Agents",
        "Total": "2000"
      }
    ]
  }
}', '2025-12-15 10:34:34.965236 +00:00', '', '2025-12-15 10:34:34.965236 +00:00', null),
        ('3b85b4f5-e38e-465d-aa07-0f05da4dee41', 'LETTER_OF_NO_OBJECTION', 'D223908612-0636', 'b2294f3c-27ed-49d8-9022-09761c918063', '{"pageSize": "A4", "marginTop": 15, "marginLeft": 15, "marginRight": 15, "orientation": "portrait", "marginBottom": 15}', '{
  "Address": "Plot #, Jinja Road, Kampala",
  "Date": "31st July 2025",
  "DestinationCountry": "South Africa",
  "ForeignLawName": "Protection of Personal Information Act 4 of 2013 (POPIA)",
  "OrganizationName": "XYZ Bank Uganda Limited",
  "Reason": "host personal data on cloud infrastructure",
  "RecipientTitle": "Executive Director",
  "ReferenceNumber": "PDPO/DO/001-RGL",
  "RequestLetterDate": "30th July 2025",
  "SignatoryName": "Baker Birikujja",
  "SignatoryTitle": "AG. NATIONAL PERSONAL DATA PROTECTION DIRECTOR"
}', '2025-12-22 15:11:39.066314 +00:00', '', '2025-12-22 15:11:39.066314 +00:00', null),
        ('00959e74-2b11-4306-a04b-449e47bb4058', 'FORM_3', 'D28408610-0038', '1a12d961-f48d-40cd-a5ed-3a962e8f66ce', '{"pageSize": "A4", "marginTop": 15, "marginLeft": 15, "marginRight": 15, "orientation": "portrait", "marginBottom": 15}', '{
  "applicant": "John Doe",
  "company": "ABC Company Limited",
  "data": {
    "applicantAddress": "P.O. Box 12345, Kampala, Uganda",
    "applicantName": "John Doe, CEO of ABC Company Limited",
    "day": "15th",
    "month": "January",
    "place": "Kampala",
    "year": "2025"
  },
  "description": "Undertaking not to process or store personal data outside Uganda by John Doe",
  "folderName": "Form3-Undertakings-2025",
  "formType": "Form 3",
  "refNumber": "FORM3-2025-001"
}', '2025-10-28 15:49:04.559906 +00:00', '', '2025-10-28 15:49:04.559906 +00:00', null),
        ('827c4bed-b321-48ba-9227-f995a83d2c7b', 'TEST_COMPLIANCE_REPORT', 'D4608111-0005', 'a4b5fa91-51b2-4869-88c2-a683d867f8b3', '{"pageSize": "A4", "marginTop": 0, "marginLeft": 0, "marginRight": 0, "orientation": "landscape", "marginBottom": 0}', '{
  "Audits": {
    "List": [
      {
        "Category": "Internal",
        "Count": "1",
        "ImplementationPct": "70%",
        "Type": "Internal Audit"
      },
      {
        "Category": "External/independent, including one from PDPO",
        "Count": "2",
        "ImplementationPct": "72%",
        "Type": "External/independent"
      }
    ]
  },
  "Breaches": {
    "List": [
      {
        "Count": "10",
        "Status": "• 8 – Resolved\n• 2 – Under investigation",
        "Type": "Data Breach",
        "Year": "2022"
      }
    ],
    "Summary": "phishing attacks",
    "RecordsLost": "32",
    "AmountLost": "2000000/="
  },
  "Complaints": {
    "List": [
      {
        "Count": "50",
        "Nature": "Data Breach",
        "Pending": "20",
        "Status": "• 40 – Resolved\n• 10 – Pending resolution"
      }
    ],
    "Summary": "in relation to clients requesting for options on how to unsubscribe from the organisation’s marketing messages.",
    "Number": "Thirty (30)",
    "PercentageResolved": "96%"
  },
  "Conclusion": {
    "Text": "Key challenges include limited awareness among third-party agents and delays in policy review cycles. The organization plans to automate training tracking and conduct bi-annual DPIAs for high-risk processing activities."
  },
  "DPIA": {
    "List": [
      {
        "Activity": "Deployment of CCTV cameras",
        "DateConcluded": "3rd January 2022"
      },
      {
        "Activity": "Processing of location data on a large scale via mobile app",
        "DateConcluded": "28th November 2021"
      }
    ]
  },
  "Declaration": {
    "Name": "Jane Mukasa",
    "SubmissionDate": "15th July 2023",
    "Title": "Data Protection Officer"
  },
  "FinancialYearEnd": "2023",
  "Introduction": {
    "Overview": "XYZ Uganda Limited operates in the financial technology sector, providing mobile money and digital payment solutions across East Africa. During the reporting period, the organization implemented a revised Data Protection Policy, conducted staff training, and appointed a dedicated Data Protection Officer to enhance compliance with the Data Protection and Privacy Act."
  },
  "Leadership": {
    "DPOAppraisalCoversReg47": "Yes, the most recent performance appraisal (March 2023) evaluated the DPO’s execution of all regulatory duties.",
    "HasDPOJobDescription": "Yes, the DPO has a job description that explicitly addresses responsibilities under Regulation 47(3), including conducting audits, maintaining ROPA, and advising on compliance.",
    "ReportsTo": "Director Audit and Assurance.",
    "TeamNumber": "three members",
    "Positions": [
      "Legal Officer",
      "Risk Analyst",
      "Internal Auditor"
    ]
  },
  "Organization": {
    "LogoText": "XYZ UGANDA LIMITED",
    "Name": "XYZ Uganda Limited"
  },
  "Policies": {
    "Intro": "XYZ Uganda Limited’s management approved the following notices/statements/disclosures, policies and procedures which are available to all staff in the policies and procedures section of the shared folder on the intranet and data subjects for notices/statements/disclosures.",
    "List": [
      {
        "ApprovalDate": "10th April 2021",
        "Policy": "Policy 1",
        "ReviewDate": "9th January 2023",
        "Title": "Data Protection and Privacy Notice",
        "TrainingsConducted": "5"
      },
      {
        "ApprovalDate": "27th May 2023",
        "Policy": "Policy 2",
        "ReviewDate": "Not applicable",
        "Title": "Data Protection and Privacy Policy",
        "TrainingsConducted": "10"
      },
      {
        "ApprovalDate": "3rd June 2021",
        "Policy": "Policy 3",
        "ReviewDate": "4th May 2023",
        "Title": "Information Security Policy",
        "TrainingsConducted": "8"
      },
      {
        "ApprovalDate": "12th July 2022",
        "Policy": "Policy 4",
        "ReviewDate": "Not applicable",
        "Title": "Records Management",
        "TrainingsConducted": "8"
      }
    ]
  },
  "Registration": {
    "Changes": [
      "The organisation has a new physical address located at Lugogo Bypass, Kampala Uganda.",
      "The organisation’s nature of business was expanded to include cross-border data processing for remittance services."
    ],
    "HasChanges": true,
    "RenewalStatus": {
      "OrganizationName": "XYZ Uganda Limited",
      "Date": "12th July 2022",
      "RegistrationNumber": "PDPO202111-0001",
      "DateOfRenewal": "30th July 2026",
      "Roles": [
        "data collector",
        "data processor",
        "data controller"
      ]
    }
  },
  "ReportSubmissionMonth": "July",
  "Training": {
    "DPOTrainings": [
      {
        "ConductedBy": "Privacy Consultants",
        "Date": "2nd October 2022",
        "Title": "Demystifying data mapping: Why it matters and how to do it well"
      }
    ],
    "InternationalPrivacyDay": "The organization commemorated International Data Privacy Day with a staff workshop, social media campaign, and distribution of privacy tip sheets to customers. Photographic evidence is attached in the annex.",
    "StaffTrainings": [
      {
        "Completed": "5",
        "Department": "Human Resources",
        "TotalStaff": "10"
      }
    ],
    "ThirdPartyTrainings": [
      {
        "Completed": "500",
        "Name": "Mobile Money Agents",
        "Total": "2000"
      }
    ]
  }
}', '2025-11-04 10:06:26.716667 +00:00', '', '2025-11-04 10:05:06.189232 +00:00', null),
        ('2ce5e96e-7313-495d-a189-33bded965ae1', 'CERTIFICATE_OF_REGISTRATION', 'D9280811-0077', '2c2bae78-e12c-41ac-8c98-97058e715b40', '{"pageSize": "A4", "marginTop": 15, "marginLeft": 0, "marginRight": 0, "orientation": "landscape", "marginBottom": 15}', '{
  "data": {
    "companyName": "GOVNET SERVICES LTD",
    "img": "https://www.pdpo.go.ug/assets/icons/Final-logos-28.png",
    "issueDate": {
      "day": "15",
      "month": "April",
      "ordinal": "th",
      "year": "2024"
    },
    "registrationNumber": "PDPO-202302-1369",
    "registrationType": "Data Collector / Data Processor / Data Controller",
    "signatoryTitle": "National Personal Data Protection Director",
    "validityPeriod": "twelve months"
  },
  "description": "Data Protection and Privacy Act Certificate for GOVNET SERVICES LTD",
  "folderName": "PDPO-April-2024",
  "formNo": "4",
  "meta": {
    "certificateType": "Data Protection Registration",
    "year": "2024"
  },
  "refNumber": "PDPO-202302-1369",
  "regulationNo": " 19(2)",
  "trackingNo": "G250212-2227"
}', '2026-01-09 10:23:28.874430 +00:00', '', '2026-01-09 10:23:28.874430 +00:00', null),
        ('6e94733c-71a4-41c2-9e8c-a0acb1cd697b', 'REGISTRATION_FORM', 'D115908111-0033', '667b3c29-46ce-4bc3-af96-0193101bae95', '{"pageSize": "A4", "marginTop": 15, "marginLeft": 15, "marginRight": 15, "orientation": "portrait", "marginBottom": 15}', '{
  "Address": {
    "Country": "Uganda",
    "County": "Central",
    "District": "Kampala",
    "Parish": "Kampala Parish",
    "Street": "Plot 123, Lumumba Avenue",
    "SubCounty": "Kampala Central",
    "Village": "Nakasero"
  },
  "Business": {
    "Activity": "AI-powered data analytics for public sector",
    "CountryOfIncorporation": "Uganda",
    "MainSector": "Information and Communication",
    "Nature": "For-profit",
    "PrimaryRegulator": "National Information Technology Authority (NITA-U)",
    "SubSector": "Software Development"
  },
  "ChildrenData": {
    "ChildrenData": {
      "ChildrenData": "National ID",
      "LawfulBasis": "Names"
    },
    "CollectsChildrenData": "No"
  },
  "DPO": {
    "Address": {
      "Country": "Uganda",
      "County": "Central",
      "District": "Kampala",
      "Parish": "Kampala Parish",
      "SubCounty": "Kampala Central",
      "Village": "Nakasero"
    },
    "Certifications": "CIPP/A, GDPR Practitioner",
    "DPOType": "Internal",
    "Email": "dpo@sunbird.ai",
    "FirstName": "Jane",
    "LastName": "Mukasa",
    "Memberships": "International Association of Privacy Professionals (IAPP)",
    "OtherTitles": "Compliance Manager",
    "Phone": "+256 752 987654",
    "ProfessionalTitle": "Chief Privacy Officer",
    "Qualifications": "LLB, LLM in Data Law",
    "YearsOfExperience": "8"
  },
  "DataCollection": {
    "Education Information": "EDUCATION QUALIFICATIONS",
    "Identifiers": "IDENTIFICATION NUMBER",
    "Individual''s Commercial Information": "RECORDS OF PERSONAL PROPERTY"
  },
  "Disclosure": {
    "Bodies": [
      {
        "BodyName": "Ministry of Education",
        "PurposeName": "Program evaluation"
      },
      {
        "BodyName": "Cloud Service Provider (AWS)",
        "PurposeName": "Data storage and processing"
      }
    ],
    "Countries": [
      {
        "CountryName": "Uganda",
        "PurposeName": "Program evaluation"
      },
      {
        "CountryName": "Kenya",
        "PurposeName": "Data storage and processing"
      }
    ],
    "TransfersOutsideUganda": "Yes"
  },
  "Documents": {
    "HasDataProtectionPolicy": true,
    "HasForm3": true,
    "HasSecurityPolicy": true
  },
  "Organization": {
    "Category": "Data Controller",
    "Email": "contact@sunbird.ai",
    "EntityType": "Private Company Limited by Shares",
    "IsMobileMoneyAgent": "NO",
    "Name": "SUNBIRD AI LTD",
    "Phone": "+256 772 123456",
    "RegistrationNumber": "80010001234567"
  },
  "Purpose": {
    "AnnualGrowth": "20",
    "Law": "Data Protection and Privacy Act, Cap. 97",
    "Purpose": "To deliver AI-driven insights for education and health programs",
    "RetentionPeriod": "5"
  },
  "Security": {
    "Network": "firewalls",
    "Staff training": "access controls"
  }
}', '2025-11-11 10:51:59.034161 +00:00', '', '2025-11-11 10:51:59.034161 +00:00', null),
        ('89015a43-c3c7-438f-9294-997ef575a793', 'BREACH_INVESTIGATION_REPORT', 'D2154081211-0316', '3ec8ef17-c6cc-4125-8166-564059ae4e46', '{"pageSize": "A4", "marginTop": 15, "marginLeft": 15, "marginRight": 15, "orientation": "portrait", "marginBottom": 15}', '{
  "Organization": {
    "Name": "National Social Security Fund (NSSF)",
    "Type": "quasi-government agency.",
    "SectorOfBusiness": "responsible for the collection, safekeeping, responsible investment, and distribution of retirement funds from employees of the private sector in Uganda who are not covered by the Government Retirement Scheme.",
    "RegulatorName": "National Social Security Fund Act (As Amended)",
    "RegistrationNumber": "PDPO-202111-0001"
  },
  "ReportDate": "March 22, 2024",
  "Breach": {
    "Date": "5th May 2024",
    "Description": "a weekly large cash return report for Financial Intelligence Authority was mistakenly sent to UAP Old Mutual via their customer service email (clientrelationssufs@uap-group.com)",
    "AffectedSubjectsCount": "391",
    "DataExposed": "customer name, NSSF number, benefit amount paid and voluntary amount paid by the customer for all payouts above Twenty (20) million Ugandan shillings"
  },
  "Investigation": {
    "Summary": "A representative from NSSF contacted PDPO to officially report a data security breach they had discovered. According to Regulation 33(2) of the Data Protection and Privacy Regulations 2021, the notification of data security breaches must be submitted using Form 7. Following our guidance, they completed Form 7 to provide additional details about the incident and sent it to breachreport@pdpo.go.ug. The form serves as a comprehensive method to document and communicate specific details of the breach."
  },
  "ImpactAssessment": {
    "Intro": "Following the receipt of the data security breach notification, the Personal Data Protection decided to carry out an impact assessment of the reported breach on the affected data subjects.",
    "Risk": {
      "Level": "maximum",
      "Reason": "it’s extremely easy to identify people using the exposed data and the data contains financial information which is a special category of personal data",
      "Description": "The disclosure posed a maximum risk to the data subjects since its extremely easy to identify people using the exposed data and the data contains financial information which is a special category of personal data."
    },
    "Harm": {
      "Level": "negligible",
      "Mitigation": "promptly initiated a recall of the personal data copies that were sent to an unauthorized individual at UAP Old Mutual"
    },
    "Consequences": "No potential consequences are anticipated as both the email and the leaked records have been deleted from the UAP database and email systems."
  },
  "Findings": {
    "BreachDetails": "As a result of the data security breach, sensitive/special personal data of data subjects was exposed to an unauthorized party. The disclosed information includes customer names, NSSF numbers, and financial details such as the benefits paid amount and voluntary amount paid by the customer. This breach compromises the privacy and confidentiality of the affected individuals'' personal information.",
    "Cause": "It was determined that an employee of NSSF accidentally sent an email containing sensitive/special personal data to two unauthorized recipients at UAP Old Mutual instead of the intended recipient at Financial Intelligence Authority.",
    "ActionsIntro": "Two successful actions were executed by the NSSF team:",
    "ActionsTaken": [
      "Firstly, they initiated the recall of the email sent to one of the recipients, thereby preventing access to the email''s contents.",
      "Secondly, they held a meeting with the Head of the IT department at UAP Old Mutual to ensure the permanent deletion of the email from the server containing the email database. A confirmation of this action was subsequently sent to them via email."
    ],
    "DataSubjectNotification": "The affected data subjects were not informed because swift measures were taken to delete the data from UAP Old Mutual’s computer systems. The prompt action ensured that the data was removed before any unauthorized access or dissemination could occur, thus mitigating potential risks to the affected individuals."
  },
  "Conclusion": {
    "Text": "In light of these findings, PDPO intends not to pursue any enforcement action since the data security breach happened as a result of human error. NSSF as the data controller and Data Collector reported the data security breach within regulatory time and promptly initiated a recall of the personal data copies that were sent to an unauthorized individual at UAP Old Mutual to remedy the situation. NSSF further worked with the IT Department at UAP Old Mutual to ensure that any copies of the data are deleted from the IT systems at UAP Old Mutual. The PDPO prioritizes data protection and expects organizations to implement robust safeguards for personal data. We will continue to monitor National Social Security Fund''s compliance with the Data Protection and Privacy Act and its Regulations."
  },
  "Recommendations": [
    "Initiate communication with UAP Old Mutual Limited and formally request access to their system logs to verify whether the files were erased.",
    "Adopt a policy of password protecting all documents containing personal data prior to dissemination to recipients external to the organization. This measure serves to enhance data security and confidentiality, mitigating the risk of unauthorized access or breaches. The password and data files should be shared using different communication channels to create a layer of added security.",
    "Enhance employee awareness on data protection and privacy by conducting regular training sessions. These sessions can cover topics such as the importance of safeguarding personal data, the risks associated with data security breaches, and the legal implications of mishandling sensitive information.",
    "Integrate the systems of NSSF and FIA to establish a centralized repository for secure data storage and access. This will reduce the risk of errors associated with manual transfers."
  ]
}', '2025-11-21 09:04:54.335332 +00:00', '', '2025-11-21 09:04:54.335332 +00:00', null),
        ('2be829ba-cc9a-4601-9008-03a882e0a3d2', 'COMPLAINTS_DECISION', 'D211008211-0320', '4ad8ef00-66b7-44c5-b780-df44790074f6', '{"pageSize": "A4", "marginTop": 15, "marginLeft": 15, "marginRight": 15, "orientation": "portrait", "marginBottom": 15}', '{
  "Cover": {
    "AddressLine1": "1600 Amphitheatre Parkway",
    "AddressLine2": "Mountain View, California, United States of America",
    "Complainant": "SSEKAMWA FRANK AND THREE OTHERS",
    "CopyTo": "Attorney General, Minister of ICT and National Guidance, Deputy Attorney General, Solicitor General, Permanent Secretary, Ministry of ICT and National Guidance, Chairperson Board of Directors, NITA–U, Executive Director, NITA–U, Complainants",
    "Date": "18th July 2025",
    "Recipient": "Google LLC",
    "Ref": "PDPO/CI/003-CR",
    "Respondent": "GOOGLE LLC",
    "SignatoryName": "Baker Birikujja",
    "SignatoryTitle": "AG. NATIONAL PERSONAL DATA PROTECTION DIRECTOR"
  },
  "Decision": {
    "AppealRights": "Any party aggrieved by this decision may appeal to the Minister of ICT and National Guidance within thirty (30) days from the date of the notice of this decision, as stipulated in Regulation 46 of the Data Protection and Privacy Regulations.",
    "BackgroundFacts": "On 8th November 2024, the Personal Data Protection Office received a complaint filed by Mr. Ssekamwa Frank, Ms. Leni Sharon Pamela, Mr. Amumpaire Raymond and Ms. Awino Mercy (hereinafter referred to as “the Complainants”) against Google LLC (hereinafter referred to as “the Respondent”). The Complainants alleged that Google LLC violated Uganda’s Data Protection and Privacy Act, Cap. 97 and the Data Protection and Privacy Regulations. In particular, the complaints asserted three main breaches:\n\na) that Google LLC, as a data collector, controller, and processor failed to register with PDPO as required by the Data Protection and Privacy Act, Cap 97 and its Regulations;\n\nb) that Google unlawfully transferred the Complainants’ personal data outside Uganda without meeting the legal conditions enshrined in the law, contrary to the Data Protection and Privacy Act, Cap 97 and its Regulations; and\n\nc) The Complainants claimed these actions infringed their data protection and privacy rights and caused them distress, for which they seek remedies and compensation.\n\nBy letter dated 12th March 2025, PDPO directed the Respondent to file a written response within fourteen (14) days. The Respondent did not respond by that deadline and, only on 3rd July 2025, requested a two-week extension. In view of the Respondent’s delay, and to ensure a prompt resolution consistent with principles of fairness under Regulation 42(9), PDPO granted a one-week extension. The Respondent thereafter filed its response on 10th July 2025.",
    "Complainants": [
      "SSEKAMWA FRANK",
      "LENI SHARON PAMELA",
      "AMUMPAIRE RAYMOND",
      "AWINO MERCY"
    ],
    "ComplainantsCount": "four",
    "ComplaintDate": "8th November 2024",
    "ComplaintNumber": "08/11/24/6683",
    "DecisionDate": "18th",
    "DecisionMonth": "July",
    "DecisionYear": "2025",
    "Declarations": [
      "Google LLC qualifies as a data controller and collector within the meaning of the Data Protection and Privacy Act, Cap. 97;",
      "Google LLC’s failure to register with PDPO is a violation of Section 29 of the Act and Regulation 15 of the Regulations;",
      "Google LLC’s transfer of personal data of Ugandan citizens to jurisdictions outside Uganda, without demonstrating adequate safeguards or accountability, is in breach of Section 19 of the Act and Regulation 30."
    ],
    "Issues": [
      "Whether Google LLC qualifies as a data controller, collector, or processor within the meaning of the Data Protection and Privacy Act, Cap 97.",
      "Whether Google LLC is registered with PDPO and, if not, whether such non-registration constitutes a violation of the Data Protection and Privacy Act, Cap 97.",
      "Whether the Respondent’s transfer of the Complainants’ personal data to jurisdictions outside Uganda without obtaining prior approval from PDPO amounts to a violation of the Act, Cap. 97, and its Regulations.",
      "Whether the Respondent’s violation and infringement of the Act and its Regulations have caused and are likely to cause damage and distress to the Complainants and other Ugandans who use Google services.",
      "Whether the Complainants are entitled to the orders sought and other remedies arising from the Respondent’s alleged violations of the Act, Cap. 97 and its Regulations."
    ],
    "Orders": [
      "Google LLC shall register with PDPO, within thirty (30) days of this decision, in the appropriate capacity as a data collector, data controller, and/or data processor as required under the Act and Regulations. As part of its registration, Google LLC shall provide PDPO with the contact details of its designated Data Protection Officer, in accordance with the law.",
      "Google LLC shall submit, within thirty (30) days of this decision, documentary evidence of its compliance framework for cross-border transfer of personal data of Ugandan citizens, including the legal basis and accountability measures in place, as required by Section 19 of the Act and Regulation 30 of the Regulations.",
      "No order is made for data localisation at this stage; however, Google LLC is reminded that all cross-border transfers of personal data must comply fully with Ugandan law.",
      "PDPO does not have authority to award compensation or interest. Any claims for compensation for damage or distress must be pursued by the Complainants before a court of competent jurisdiction, in accordance with Section 33(1) of the Act.",
      "PDPO reserves the right to make further orders or directions as may be necessary based on compliance monitoring and any additional evidence that may arise."
    ],
    "ResolvedIssues": [
      {
        "ComplainantsSubmission": "The Complainants submitted that Google LLC, through its services offered in Uganda, acts as a data controller, collector and processor. They alleged that Google collects various categories of personal data, including names, nationality, email address, age, date of birth, unique online identifiers, browsing history, and location data from Ugandan users. Further, the Complainants argued that Google determines the purposes and means for which this personal data is processed, thereby meeting the statutory definitions under the Act.",
        "Determination": "Section 2 of the Data Protection and Privacy Act, Cap 97, provides the following definitions:\n• A “data controller” is “a person who alone, jointly with other persons or in common with other persons or as a statutory duty determines the purposes for and the manner in which personal data is processed or is to be processed”.\n• A “data collector” is “a person who collects personal data”.\n• A “data processor” is “a person, other than an employee of the data controller, who processes the data on behalf of the data controller”.\n\nIn view of the above definitions and the facts presented, PDPO finds that Google LLC, by collecting personal data from users in Uganda and determining the purposes and means of such processing, qualifies both as a data controller and a data collector within the meaning of the Act.",
        "RespondentSubmission": "The Respondent acknowledged that it provides Google services to users in Uganda, including the Complainants. The Respondent’s Privacy Policy explicitly outlines the types of personal data it collects and the purposes of processing, which include analytics, personalization, security, communication, and provision of services.",
        "Title": "Whether Google LLC qualifies as a data controller, collector, or processor within the meaning of the Data Protection and Privacy Act, Cap 97."
      },
      {
        "ComplainantsSubmission": "The Complainants submitted that Google LLC is not registered with the Personal Data Protection Office (PDPO) as required under Section 29 of the Act and Regulation 15 of the Regulations. In support of this, they attached a copy of PDPO’s register of data collectors, controllers, and processors, which does not include Google LLC.",
        "Determination": "PDPO finds that the absence of a gazetted exemption under Regulation 15(2) does not render the general registration requirement under Regulation 15(1) inoperative. Google LLC, as a data controller and collector subject to the provisions of the Act and Regulations, remains bound to comply with the registration requirement. Its non-registration constitutes a violation of Section 29 of the Act and Regulation 15 of the Regulations.",
        "RespondentSubmission": "The Respondent did not dispute that it is not registered with PDPO. However, Google LLC submitted that its non-registration does not amount to a violation of the Act or the Regulations. Google argued that while Regulation 15(1) generally requires every data collector, data processor, or data controller to register with PDPO, this requirement is “subject to” Regulation 15(2), which allows PDPO to exempt certain categories from registration by notice in the Gazette.",
        "Title": "Whether Google LLC is registered with PDPO and, if not, whether such non-registration constitutes a violation of the Data Protection and Privacy Act, Cap 97."
      },
      {
        "ComplainantsSubmission": "The Complainants submitted that Google LLC, while not registered with PDPO, collects, processes, and transfers the personal data of Ugandan citizens to jurisdictions outside Uganda without obtaining the required prior approval from PDPO. They contend that this conduct contravenes Sections 19 and 29 of the Data Protection and Privacy Act, Cap. 97, as well as Regulations 15 and 30 of the Data Protection and Privacy Regulations.",
        "Determination": "Section 1 of the Data Protection and Privacy Act, Cap. 97, expressly provides that the Act applies to “a person, institution or public body outside Uganda who collects, processes, holds or uses personal data relating to Ugandan citizens”. This establishes the Act’s extra-territorial application. PDPO finds that Google LLC has not demonstrated compliance with the Act and Regulations on cross-border transfers. Google LLC is in violation of Section 19 of the Act and Regulation 30.",
        "RespondentSubmission": "Google LLC denied breaching any statutory provisions concerning the transfer of personal data outside Uganda. The Respondent argued that Section 19 of the Act, which regulates the processing and storage of personal data outside Uganda, applies only to data controllers and processors based in Uganda.",
        "Title": "Whether the Respondent’s transfer of the Complainants’ personal data to jurisdictions outside Uganda without obtaining prior approval from PDPO amounts to a violation of the Act, Cap. 97, and its Regulations."
      },
      {
        "ComplainantsSubmission": "The Complainants submitted that Google LLC’s failure to register with PDPO, as well as its ongoing transfer of personal data outside Uganda without meeting the required legal safeguards, exposed them and other Ugandan users to risk of unauthorized access and misuse of their data.",
        "Determination": "Google LLC’s failure to register with PDPO meant that the Complainants had no means of knowing or contacting the designated Data Protection Officer for Uganda. The inability to identify or contact a responsible person... caused and is likely to continue causing genuine distress to the Complainants.",
        "RespondentSubmission": "Google LLC denied that its actions have caused or are likely to cause any actual damage or distress to the Complainants or other Ugandan users.",
        "Title": "Whether the Respondent’s violation and infringement of the Act and its Regulations have caused and are likely to cause damage and distress to the Complainants and other Ugandans who use Google services."
      }
    ],
    "Respondent": "GOOGLE LLC",
    "SignatoryName": "Baker Birikujja",
    "SignatoryTitle": "AG. NATIONAL PERSONAL DATA PROTECTION DIRECTOR"
  }
}', '2025-11-21 11:59:10.634804 +00:00', '', '2025-11-21 11:59:10.634804 +00:00', null),
        ('8db24b0e-391b-421c-a2ac-e9361ae2bdf2', 'COMPLAINT_LETTER', 'D2530081011-0330', '535a61e0-0ca1-42c1-aa98-a2e6f131a843', '{"pageSize": "A4", "marginTop": 15, "marginLeft": 15, "marginRight": 15, "orientation": "portrait", "marginBottom": 15}', '{
  "AffectedData": [
    {
      "Name": "Name",
      "Options": [
        "Option 1",
        "Option 2"
      ]
    },
    {
      "Name": "E-mail address",
      "Options": [
        "Option A",
        "Option B"
      ]
    }
  ],
  "Complainant": {
    "Address": "KAMPALA",
    "Name": "SPECTOR HARVEY",
    "Occupation": "Customer",
    "Phone": "256701347872",
    "Reason": "HANDLING OF MY PERSONAL DATA IN YOUR POSSESSION"
  },
  "TrackingNo": "TRK001",
  "Date": "29th July 2025"
}', '2025-11-25 07:40:30.404751 +00:00', '', '2025-11-25 07:40:30.404751 +00:00', null),
        ('6cc98ef4-5315-4095-a032-711a4418e1d3', 'ANNUAL_COMPLIANCE_REPORT', 'D458081012-0479', '7cc43c8c-f8d8-4eef-a5f2-48112a175e41', '{"pageSize": "A4", "marginTop": 15, "marginLeft": 15, "marginRight": 15, "orientation": "portrait", "marginBottom": 15}', '{
  "Audits": {
    "List": [
      {
        "Category": "Internal",
        "Count": "1",
        "ImplementationPct": "70%",
        "Type": "Internal Audit"
      },
      {
        "Category": "External/independent, including one from PDPO",
        "Count": "2",
        "ImplementationPct": "72%",
        "Type": "External/independent"
      }
    ]
  },
  "Breaches": {
    "AmountLost": "2000000/=",
    "List": [
      {
        "Count": "10",
        "Status": "• 8 – Resolved\n• 2 – Under investigation",
        "Type": "Data Breach",
        "Year": "2022"
      }
    ],
    "RecordsLost": "32",
    "Summary": "phishing attacks"
  },
  "Complaints": {
    "List": [
      {
        "Count": "50",
        "Nature": "Data Breach",
        "Pending": "20",
        "Status": "• 40 – Resolved\n• 10 – Pending resolution"
      }
    ],
    "Number": "Thirty (30)",
    "PercentageResolved": "96%",
    "Summary": "in relation to clients requesting for options on how to unsubscribe from the organisation’s marketing messages."
  },
  "Conclusion": {
    "Text": "Key challenges include limited awareness among third-party agents and delays in policy review cycles. The organization plans to automate training tracking and conduct bi-annual DPIAs for high-risk processing activities."
  },
  "DPIA": {
    "List": [
      {
        "Activity": "Deployment of CCTV cameras",
        "DateConcluded": "3rd January 2022"
      },
      {
        "Activity": "Processing of location data on a large scale via mobile app",
        "DateConcluded": "28th November 2021"
      }
    ]
  },
  "Declaration": {
    "Name": "Jane Mukasa",
    "SubmissionDate": "15th July 2023",
    "Title": "Data Protection Officer"
  },
  "FinancialYearEnd": "2023",
  "Introduction": {
    "Overview": "XYZ Uganda Limited operates in the financial technology sector, providing mobile money and digital payment solutions across East Africa. During the reporting period, the organization implemented a revised Data Protection Policy, conducted staff training, and appointed a dedicated Data Protection Officer to enhance compliance with the Data Protection and Privacy Act."
  },
  "Leadership": {
    "DPOAppraisalCoversReg47": "Yes, the most recent performance appraisal (March 2023) evaluated the DPO’s execution of all regulatory duties.",
    "HasDPOJobDescription": "Yes, the DPO has a job description that explicitly addresses responsibilities under Regulation 47(3), including conducting audits, maintaining ROPA, and advising on compliance.",
    "Positions": [
      "Legal Officer",
      "Risk Analyst",
      "Internal Auditor"
    ],
    "ReportsTo": "Director Audit and Assurance.",
    "TeamNumber": "three members"
  },
  "Organization": {
    "LogoText": "XYZ UGANDA LIMITED",
    "Name": "XYZ Uganda Limited"
  },
  "Policies": {
    "Intro": "XYZ Uganda Limited’s management approved the following notices/statements/disclosures, policies and procedures which are available to all staff in the policies and procedures section of the shared folder on the intranet and data subjects for notices/statements/disclosures.",
    "List": [
      {
        "ApprovalDate": "10th April 2021",
        "Policy": "Policy 1",
        "ReviewDate": "9th January 2023",
        "Title": "Data Protection and Privacy Notice",
        "TrainingsConducted": "5"
      },
      {
        "ApprovalDate": "27th May 2023",
        "Policy": "Policy 2",
        "ReviewDate": "Not applicable",
        "Title": "Data Protection and Privacy Policy",
        "TrainingsConducted": "10"
      },
      {
        "ApprovalDate": "3rd June 2021",
        "Policy": "Policy 3",
        "ReviewDate": "4th May 2023",
        "Title": "Information Security Policy",
        "TrainingsConducted": "8"
      },
      {
        "ApprovalDate": "12th July 2022",
        "Policy": "Policy 4",
        "ReviewDate": "Not applicable",
        "Title": "Records Management",
        "TrainingsConducted": "8"
      }
    ]
  },
  "Registration": {
    "Changes": [
      "The organisation has a new physical address located at Lugogo Bypass, Kampala Uganda.",
      "The organisation’s nature of business was expanded to include cross-border data processing for remittance services."
    ],
    "HasChanges": true,
    "RenewalStatus": {
      "Date": "12th July 2022",
      "DateOfRenewal": "30th July 2026",
      "OrganizationName": "XYZ Uganda Limited",
      "RegistrationNumber": "PDPO202111-0001",
      "Roles": [
        "data collector",
        "data processor",
        "data controller"
      ]
    }
  },
  "ReportSubmissionMonth": "July",
  "Training": {
    "DPOTrainings": [
      {
        "ConductedBy": "Privacy Consultants",
        "Date": "2nd October 2022",
        "Title": "Demystifying data mapping: Why it matters and how to do it well"
      }
    ],
    "InternationalPrivacyDay": "The organization commemorated International Data Privacy Day with a staff workshop, social media campaign, and distribution of privacy tip sheets to customers. Photographic evidence is attached in the annex.",
    "StaffTrainings": [
      {
        "Completed": "5",
        "Department": "Human Resources",
        "TotalStaff": "10"
      }
    ],
    "ThirdPartyTrainings": [
      {
        "Completed": "500",
        "Name": "Mobile Money Agents",
        "Total": "2000"
      }
    ]
  }
}', '2025-12-04 07:26:58.056258 +00:00', '', '2025-12-04 07:26:58.056258 +00:00', null),
        ('2bc5896b-2f43-447a-a7c4-2453a1707259', 'DATA_PROTECTION_AND_IMPACT_ASSESSMENT_REPORT', 'D293008312-0667', 'fd45e77b-8b0d-4094-b65b-9ac7109ff575', '{"pageSize": "A4", "marginTop": 15, "marginLeft": 15, "marginRight": 15, "orientation": "portrait", "marginBottom": 15}', '{
  "Cover": {
    "Address": "National Information Technology Authority - Uganda<br>Plot 32, Lumumba Avenue, Kampala",
    "CompanyName": "NITA-U",
    "Date": "28th May 2025",
    "Ref": "PDPO/CI/003–ACR"
  },
  "FinancialYear": "2023-2024",
  "OrganizationName": "SUNBIRD AI",
  "Recommendations": {
    "Attachments": [
      {
        "SubItems": [],
        "Text": "Attach updated privacy policy and training materials."
      }
    ],
    "Audits": [
      {
        "SubItems": [
          "Ensure audit scope includes technical and organizational controls.",
          "Submit audit summary to the PDPO."
        ],
        "Text": "Plan for an independent data protection audit every two years."
      }
    ],
    "Breaches": [
      {
        "SubItems": [
          "Document response times and lessons learned.",
          "Report outcomes to senior management."
        ],
        "Text": "Conduct mock data breach drills annually."
      }
    ],
    "Complaints": [
      {
        "SubItems": [
          "Display complaint procedures on the organization’s website.",
          "Include information on internal escalation timelines."
        ],
        "Text": "Implement multi-channel awareness campaigns for complaint mechanisms."
      }
    ],
    "Conclusion": [
      {
        "SubItems": [
          "Ensure continuous improvement in compliance practices.",
          "Implement a quarterly compliance review cycle."
        ],
        "Text": "The organization has made progress but requires stronger monitoring mechanisms."
      }
    ],
    "DPIA": [
      {
        "SubItems": [
          "Document risks and mitigation measures.",
          "Review DPIAs annually or upon significant system changes."
        ],
        "Text": "Conduct Data Protection Impact Assessments for all high-risk projects."
      }
    ],
    "Introduction": [
      {
        "Text": "Provide a brief overview of the organization’s data processing activities."
      }
    ],
    "Leadership": [
      {
        "SubItems": [
          "Ensure DPO reports to senior management.",
          "Provide sufficient resources for the DPO to carry out responsibilities effectively."
        ],
        "Text": "Update DPO job description to include all duties under Regulation 47(3)."
      },
      {
        "SubItems": [
          "Include representatives from IT, Legal, and HR departments."
        ],
        "Text": "Establish a Data Governance Committee to oversee compliance progress."
      }
    ],
    "Notices": [
      {
        "SubItems": [
          "Ensure notices are clear and accessible on all platforms.",
          "Translate notices into local languages where applicable."
        ],
        "Text": "Develop privacy notices for all data collection points."
      },
      {
        "SubItems": [],
        "Text": "Submit current Data Privacy Policy to PDPO."
      }
    ],
    "Registration": [
      {
        "SubItems": [],
        "Text": "Renewal application was not submitted on time."
      },
      {
        "SubItems": [
          "Identify all systems handling personal data.",
          "Ensure registration details accurately reflect actual processing activities."
        ],
        "Text": "Conduct data mapping to inform future updates to registered particulars."
      }
    ],
    "Training": [
      {
        "SubItems": [],
        "Text": "Conduct mandatory refresher training for all staff."
      },
      {
        "SubItems": [
          "Send quarterly reminders to contractors.",
          "Require signed acknowledgment of data policies."
        ],
        "Text": "Improve third-party training with the following actions:"
      }
    ]
  },
  "SignatoryName": "Baker Birikujja",
  "SignatorySignature": "https://www.pdpo.go.ug/assets/icons/Final-logos-28.png"
}', '2025-12-29 12:07:30.559000 +00:00', '', '2025-12-29 12:07:30.559000 +00:00', null),
        ('810933eb-4114-4ccf-81e0-5703b744bfe9', 'COMPLIANCE_REPORT', 'D620811-0056', 'c62f5e95-e1b6-4318-b76e-8401e2266add', '{"pageSize": "A4", "marginTop": 15, "marginLeft": 15, "marginRight": 15, "orientation": "portrait", "marginBottom": 15}', '{
  "Cover": {
    "Address": "National Information Technology Authority - Uganda<br>Plot 32, Lumumba Avenue, Kampala",
    "CompanyName": "NITA-U",
    "Date": "28th May 2025",
    "Ref": "PDPO/CI/003–ACR"
  },
  "FinancialYear": "2023-2024",
  "OrganizationName": "SUNBIRD AI",
  "SignatoryName": "Baker Birikujja",
  "SignatorySignature": "https://www.pdpo.go.ug/assets/icons/Final-logos-28.png",
  "Sections": [
    {
      "section": "Introduction",
      "recommendation": "Provide a brief overview of the organization’s data processing activities."
    },
    {
      "section": "Registration",
      "recommendation": "Renewal application was not submitted on time."
    },
    {
      "section": "Registration",
      "recommendation": "Conduct data mapping to inform future updates to registered particulars.\n<ul><li>Identify all systems handling personal data.</li><li>Ensure registration details accurately reflect actual processing activities.</li></ul>"
    },
    {
      "section": "Leadership",
      "recommendation": "Update DPO job description to include all duties under Regulation 47(3).\n<ul><li>Ensure DPO reports to senior management.</li><li>Provide sufficient resources for the DPO to carry out responsibilities effectively.</li></ul>"
    },
    {
      "section": "Leadership",
      "recommendation": "Establish a Data Governance Committee to oversee compliance progress.\n<ul><li>Include representatives from IT, Legal, and HR departments.</li></ul>"
    },
    {
      "section": "Training",
      "recommendation": "Conduct mandatory refresher training for all staff."
    },
    {
      "section": "Training",
      "recommendation": "Improve third-party training with the following actions:\n<ul><li>Send quarterly reminders to contractors.</li><li>Require signed acknowledgment of data policies.</li></ul>"
    },
    {
      "section": "Notices",
      "recommendation": "Develop privacy notices for all data collection points.\n<ul><li>Ensure notices are clear and accessible on all platforms.</li><li>Translate notices into local languages where applicable.</li></ul>"
    },
    {
      "section": "Notices",
      "recommendation": "Submit current Data Privacy Policy to PDPO."
    },
    {
      "section": "DPIA",
      "recommendation": "Conduct Data Protection Impact Assessments for all high-risk projects.\n<ul><li>Document risks and mitigation measures.</li><li>Review DPIAs annually or upon significant system changes.</li></ul>"
    },
    {
      "section": "Audits",
      "recommendation": "Plan for an independent data protection audit every two years.\n<ul><li>Ensure audit scope includes technical and organizational controls.</li><li>Submit audit summary to the PDPO.</li></ul>"
    },
    {
      "section": "Breaches",
      "recommendation": "Conduct mock data breach drills annually.\n<ul><li>Document response times and lessons learned.</li><li>Report outcomes to senior management.</li></ul>"
    },
    {
      "section": "Complaints",
      "recommendation": "Implement multi-channel awareness campaigns for complaint mechanisms.\n<ul><li>Display complaint procedures on the organization’s website.</li><li>Include information on internal escalation timelines.</li></ul>"
    },
    {
      "section": "Attachments",
      "recommendation": "Attach updated privacy policy and training materials."
    },
    {
      "section": "Conclusion",
      "recommendation": "The organization has made progress but requires stronger monitoring mechanisms.\n<ul><li>Ensure continuous improvement in compliance practices.</li><li>Implement a quarterly compliance review cycle.</li></ul>"
    }
  ]
}', '2026-01-06 10:49:02.412770 +00:00', '', '2026-01-06 10:49:02.412770 +00:00', null);

insert into notify.template_data (id, template_id, key, value, created_at, updated_at)
values  ('0fa5316a-104e-4b87-a341-513d3a4aedec', null, 'platform.name', 'PDPO Portal', '2025-08-31 01:13:02.023034', '2025-10-05 07:40:00.660180'),
        ('ccc7c233-533e-4ab2-b083-0a0ad2d4c33e', null, 'platform.public.url', 'pdpo.labs.govnet.ug', '2025-08-31 01:13:02.027042', '2025-10-05 07:40:00.664658'),
        ('35a5715e-a47f-4998-8741-537bd5a73ae9', null, 'platform.domain', 'govnet.ug', '2025-08-31 01:13:02.024376', '2025-10-05 07:40:00.663793'),
        ('af2a2d85-4800-47c0-bf2c-de534ab9b9d1', null, 'support.tel', '+256 417 801 009', '2025-08-31 01:13:02.030081', '2025-10-05 07:40:00.661803'),
        ('0719570f-64ac-4b68-b827-70b98ae99f9e', null, 'support.email', 'registration@pdpo.go.ug', '2025-08-31 01:13:02.027824', '2025-10-05 07:40:00.665447'),
        ('419d4444-f652-4699-ae2c-4288209cc34e', null, 'support.team', 'PDPO Team', '2025-08-31 01:13:02.028739', '2025-10-05 07:40:00.661278'),
        ('67004920-091b-491f-9bed-f6c9459611b6', null, 'support.fax', '+256 200 707 100', '2025-08-31 01:13:02.026219', '2025-10-05 07:40:00.663013'),
        ('1b256756-c0cd-4f4d-888c-a72b57ede113', null, 'support.address', '7th floor, padre Pio House, Plot 32 Lumumba Avenue ', '2025-08-31 01:13:02.025211', '2025-10-05 07:40:00.659980'),
        ('f14c7184-20bb-4e7e-83aa-70cd1706f1ca', null, 'support.pobox', 'Personal Data Protection Office, P.O. Box 33151, Kampala-Uganda', '2025-08-31 01:13:02.029420', '2025-10-05 07:40:00.666166');

insert into notify.templates (id, key, sender, subject, email, sms, cc, bcc, created_at, updated_at)
values  ('b7b524c2-0059-4b77-bb93-3f0d3dce6581', 'auth.account-creation.failed', 'onboarding', 'Account Creation Failed - {.platform} !!', 'Hello {.firstname}.
<br/>
<p>
Unfortunately, an error occurred during the creation of your account. Please contact support at {.support.email} for further instructions
</p>
<p>
You can also visit us at {.address} to personally resolve any issues.
</p>
<p></p>
<p>regards</p>
<p>{.team}</p>
', 'Hello {.firstname}. Sorry we could not create your {.platform} account. Please try again later.', '[]', '[]', '2025-09-04 12:49:48.023314', '2025-09-04 12:49:48.023314'),
        ('1f7c79d8-06ce-45da-a67b-1412371785a7', 'deregistration.queried', 'accounts', 'Your Deregistration Application has been queried', 'Your application with Tracking number {.trackingNo} has been queried, visit the portal to update your data', 'Your application with Tracking number {.trackingNo} has been queried, visit the portal to update your data', '[]', '[]', '2025-12-08 08:06:03.976396', '2025-12-28 12:19:14.561775'),
        ('c5a2cf5f-4609-4a8d-8e1e-325668f5cb69', 'auth.signup.verify.completed', 'onboarding', 'Welcome to {.platform.name}', 'Hello {.firstname} !

Your onboarding is completed. You can access the application''s full features at

{.platform.public.url}

If you have any questions, please reach out to {.support.email} for assistance.
You can also reach our team by telephone via {.support.tel} or fax {.support.fax} or come by our offices at {.support.address}


Sincerely,

{.support.team}', 'Hello {.firstname}. Signup completed. Please login at {.platform.public.url} to login to {.platform.name}', '[]', '[]', '2025-09-04 12:49:48.023314', '2025-10-07 18:29:50.129942'),
        ('c4306421-42f9-4e19-bbd8-78390ff951ff', 'complaint.queried', 'compliance', 'Your Complaint application has been queried', 'Your complaint with tracking number {.trackingNo} has been queried, visit the portal to update your details', 'Your complaint with tracking number {.trackingNo} has been queried, visit the portal to update your details', '[]', '[]', '2025-12-02 06:37:52.981795', '2025-12-02 06:37:52.981795'),
        ('28528b24-0240-445e-8d2a-bce5ac3fca67', 'compliance.queried', 'compliance', 'Your application has been queried', 'Your compliance application with tracking {.trackingNo} has been queried. Please head to the portal and respond', 'Your compliance application with tracking {.trackingNo} has been queried. Please head to the portal and respond', '[]', '[]', '2025-11-30 19:19:49.086330', '2025-11-30 19:22:13.293757'),
        ('3f90e29c-3b26-49cf-8fe8-cf738b34e95d', 'complaint.approve', 'compliance', 'Complaint Approved', 'Hello {.name}, Your complaint report has been approved check your email address for the report attachment', 'Hello {.name}, Your complaint report has been approved and attached is your report', '[]', '[]', '2025-11-18 14:01:07.707654', '2025-11-21 09:16:30.095460'),
        ('67d14ab3-605b-4b20-b298-61ac3367ce81', 'renewal.approved', 'registrations', 'Renewal Approved', 'Hello {.name},

We’re pleased to inform you that your renewal application has been approved. Your registration number is {.registrationNumber}. Please find your certificate attached.', 'We’re pleased to inform you that your renewal application has been approved', '[]', '[]', '2025-11-26 13:29:21.530300', '2025-11-26 13:29:21.530300'),
        ('9141da46-34d1-4764-8f79-c49a303e4e84', 'complaint.submitted.organization', 'compliance', 'New Complaint Submitted via PDPO Portal', 'Dear {.organizationName},
A new complaint with {.trackingNo} has been submitted against {.organizationName}, through the PDPO Portal.
Please find the attached complaint letter with the details of the matter for your review and appropriate action.
Sincerely,
PDPO Team', 'New Complaint Submitted with tracking number {.trackingNo} via PDPO Portal', '[]', '[]', '2025-11-24 15:16:21.827575', '2025-11-25 08:18:07.652961'),
        ('659eef0c-2872-495f-ba2e-a15e3ee57a46', 'change_of_particulars.approved', 'registrations', 'Change of Particulars Approved', 'Hello {.name},

We’re pleased to inform you that your Change Of Particulars application has been approved. Your registration number is {.registrationNumber}. Please find your certificate attached.', 'We’re pleased to inform you that your Change of Particulars application has been approved', '[]', '[]', '2025-11-26 13:49:30.957366', '2025-11-26 13:49:30.957366'),
        ('623f0b37-2f41-4c79-aac5-ec20d5e4b245', 'remedial_action_plan.reviewed', 'compliance', 'Remedial Action Plan Reviewed', 'Hello {.name},

We’re pleased to inform you that your Remedial Action Plan has been reviewed', 'We’re pleased to inform you that your Remedial Action Plan has been reviewed', '[]', '[]', '2025-11-26 13:51:51.034488', '2025-11-26 13:51:51.034488'),
        ('89b996ee-0d8d-4c9a-92eb-5fb9a3c226df', 'complaint.submitted.customer', 'compliance', 'Complaint Submitted Successfully – {.organizationName} ', 'Dear {.complainantName},
Your complaint with has been submitted successfully to {.organizationName} through the PDPO Portal.
Your tracking number is: {.trackingNo}.
 Please keep this for your records and for any follow-up or escalation.
Sincerely,
PDPO Team', 'New Complaint Submitted with {.trackingNo} via PDPO Portal', '[]', '[]', '2025-11-24 15:19:33.986883', '2025-11-25 08:18:23.404278'),
        ('806009d5-5fe6-4a0f-a60d-d09a2f63ef2b', 'registration.approved', 'registration', 'Registration Application Approved', 'Hello {.name},

We’re pleased to inform you that your registration application has been approved. Your registration number is {.registrationNumber}. Please find your certificate attached.', 'Hello {.name}, We’re pleased to inform you that your registration application has been approved. Your registration number is {.registrationNumber}.', '[]', '[]', '2025-10-07 08:23:12.690537', '2025-11-26 13:27:43.353866'),
        ('a191d5ef-87f1-407b-bd36-9a0af9ad1967', 'compliance.reviewed', 'compliance', 'Compliance Reviewed', 'Hello {.name},

Your compliance report has been reviewed, and the report with recommendations is attached. You are required to submit a remedial action plan within 14 working days from today.', 'Hello {.name}, Your compliance report has been approved check your email address for the report attachment', '[]', '[]', '2025-10-24 16:44:52.875699', '2025-11-26 13:54:46.975893'),
        ('1ad0d2ad-5f0d-4908-8aa9-f94fdf4f12bc', 'complaint.reviewed', 'compliance', 'YOUR COMPLAINT HAS BEEN REVIEWED', 'Hello {.name} your complaint has been reviewed, please visit the portal for details', 'Hello {.name} your complaint has been reviewed, please visit the portal for details', '[]', '[]', '2025-12-01 05:29:51.596200', '2025-12-01 05:29:51.596200'),
        ('9a041e49-f555-415d-8d05-e09ab1d73fac', 'registration.queried', 'onboarding', 'Your Application has been queried', 'Your application with Tracking number {.trackingNo} has been queried, visit the portal to update your data', 'Your application with Tracking number {.trackingNo} has been queried', '[]', '[]', '2025-10-10 10:38:27.644385', '2025-12-01 09:49:52.936692'),
        ('2a74a273-088f-473f-b74f-8213b0e1af1f', 'remedial_action_plan.queried', 'compliance', 'Remedial Action Plan queried', 'Your remedial action plan with tracking number {.trackingNo} has been queried', 'Your remedial action plan with tracking number {.trackingNo} has been queried', '[]', '[]', '2025-12-01 05:24:51.328484', '2025-12-02 06:40:54.969200'),
        ('f2723038-f2c3-41a1-8c65-4a4899a9b667', 'certification.queried', 'compliance', 'Your Certification Application has been queried', 'Your application with Tracking number {.trackingNo} has been queried, visit the portal to update your data', 'Your application with Tracking number {.trackingNo} has been queried, visit the portal to update your data', '[]', '[]', '2025-12-08 08:07:06.201200', '2025-12-08 08:07:06.201200'),
        ('c2787ea0-2e3e-40b9-a887-8487d729954f', 'deregistration.approved', 'registrations', 'Your Company has been deregistered', 'Your application to deregister company has been approved.', 'Your application to deregister company has been approved.', '[]', '[]', '2025-12-12 10:00:15.954580', '2025-12-12 10:00:15.954580'),
        ('f1a87aef-f8b7-45f1-88c4-dc8df7d2351f', 'breach.queried', 'breach.queried', 'Your Breach Report has been queiried', 'Your breach report has been queired', 'Your breach report has been queired', '[]', '[]', '2026-01-12 09:41:27.879963', '2026-01-12 09:41:27.879963'),
        ('79625247-b881-4a09-88c6-c32d75a943e6', 'auth.signup.verify.set-password', 'auth', 'Set Password -  {.platform.name}', 'Hello {.firstname}

You''re almost done signing up on {.platform.name}. Please change your password at

https://auth.{.platform.public.url}/change-password?code={.code.encoded.code}&t1={.code.encoded.t1}

If you have any enquiries, please reach out to {.support.email} for assistance.
You can also reach our team by telephone via {.support.tel} or fax {.support.fax} or come by our offices at {.support.address}

Sincerely,

{.support.team}', 'Hello {.firstname}. Signup almost completed. Go to {.passwordUrl} to change password. {.platform.name}', '[]', '[]', '2025-09-04 12:49:48.023314', '2026-01-01 09:13:35.531546'),
        ('0afc0f8e-8702-4f07-b5cb-394e597a28bb', 'auth.signup.verify.contact', 'onboarding', 'Email Verification - {.platform.name}', 'Hello {.firstname} !


Thank you for signing up to {.platform.name}. Please click the link below to verify your email.

https://auth.{.platform.public.url}/verify-email?code={.code.encoded.code}&t1={.code.encoded.t1}

Please note that this link and code are valid until {.expiresAt}


If you have trouble completing verification, please reach out to {.support.email} for assistance.
You can also reach our team by telephone via {.support.tel} or fax {.support.fax} or come by our offices at {.support.address}


Sincerely,

{.support.team}', 'Hello {.firstname}. Your signup verification code is {.code}. {.support.team}', '[]', '[]', '2025-09-04 12:49:48.023314', '2026-01-01 09:13:57.384935'),
        ('1172e65d-8ef6-4895-972f-b0d67936336a', 'certification.approved', 'certification', 'Certification approved', 'Your certification has been approved', 'Your certification has been approved', '[]', '[]', '2026-01-05 10:05:58.638879', '2026-01-05 10:05:58.638879');

insert into config.payment_processor_params (id, processor_id, param_key, param_value, created_at, updated_at)
values  ('03f69ba8-2e47-40ca-b227-3fd3b4bd80a1', '010c440b-c208-4c1f-a4bc-389ee13c65f0', 'publicKey', 'GVBLPUB-202510021517478PAT3KZ3QUDXREK2J9', '2025-10-02 15:24:30.429528', '2025-10-02 15:24:30.429528'),
        ('5e7d1df5-faa3-49b4-ab2c-a78944367bec', '010c440b-c208-4c1f-a4bc-389ee13c65f0', 'baseURL', 'https://gwapisdbx.govbill.ug', '2025-10-02 15:25:03.084028', '2025-10-02 15:25:03.084028');