# AnomalyIncidentStatusEditOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Category** | Pointer to **string** | Event category filter, comma-separated. Required when selectAll is true. 11: Access, 12: Authentication, 13: Roaming, 14: Wireless Network, 15: Wired Network, 16: Link, 17: WAN and Services, 18: Device Status, 19: Security. | [optional] 
**EndTime** | **int64** | End time in milliseconds (Unix timestamp). unit: millisecond | 
**Incidents** | Pointer to [**[]AnomalyBriefQueryVO**](AnomalyBriefQueryVO.md) | List of anomaly event objects to operate on, identified by anomaly code and MAC. Optional when &#39;selectAll&#39; is true; required (non-empty) when &#39;selectAll&#39; is not true. | [optional] 
**Level** | Pointer to **int32** | Event severity level filter. 0: Critical, 1: Error, 2: Warning, 3: Info. | [optional] 
**ObjectType** | Pointer to **string** | Object type filter, comma-separated (e.g. &#39;ap,wirelessClient&#39;). Required when selectAll is true. | [optional] 
**SearchKey** | Pointer to **string** | Search keyword for event content, device name/MAC/IP. Required when selectAll is true. | [optional] 
**SelectAll** | Pointer to **bool** | Whether to select all incidents. If true, &#39;incidents&#39; list items are excluded; otherwise only listed items are processed. | [optional] 
**StartTime** | **int64** | Start time in milliseconds (Unix timestamp). unit: millisecond | 
**Status** | **int32** | Current event status. 0: Unresolved, 1: Resolved, 2: Ignored, 3: Ongoing, 4：Mac Ignored | 
**TargetStatus** | **int32** | Target event status for modification. This field is required. 0: Unresolved 1: Resolved, 2: Ignored (legacy), 4: Mac Ignored | 

## Methods

### NewAnomalyIncidentStatusEditOpenApiVO

`func NewAnomalyIncidentStatusEditOpenApiVO(endTime int64, startTime int64, status int32, targetStatus int32, ) *AnomalyIncidentStatusEditOpenApiVO`

NewAnomalyIncidentStatusEditOpenApiVO instantiates a new AnomalyIncidentStatusEditOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAnomalyIncidentStatusEditOpenApiVOWithDefaults

`func NewAnomalyIncidentStatusEditOpenApiVOWithDefaults() *AnomalyIncidentStatusEditOpenApiVO`

NewAnomalyIncidentStatusEditOpenApiVOWithDefaults instantiates a new AnomalyIncidentStatusEditOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCategory

`func (o *AnomalyIncidentStatusEditOpenApiVO) GetCategory() string`

GetCategory returns the Category field if non-nil, zero value otherwise.

### GetCategoryOk

`func (o *AnomalyIncidentStatusEditOpenApiVO) GetCategoryOk() (*string, bool)`

GetCategoryOk returns a tuple with the Category field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCategory

`func (o *AnomalyIncidentStatusEditOpenApiVO) SetCategory(v string)`

SetCategory sets Category field to given value.

### HasCategory

`func (o *AnomalyIncidentStatusEditOpenApiVO) HasCategory() bool`

HasCategory returns a boolean if a field has been set.

### GetEndTime

`func (o *AnomalyIncidentStatusEditOpenApiVO) GetEndTime() int64`

GetEndTime returns the EndTime field if non-nil, zero value otherwise.

### GetEndTimeOk

`func (o *AnomalyIncidentStatusEditOpenApiVO) GetEndTimeOk() (*int64, bool)`

GetEndTimeOk returns a tuple with the EndTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndTime

`func (o *AnomalyIncidentStatusEditOpenApiVO) SetEndTime(v int64)`

SetEndTime sets EndTime field to given value.


### GetIncidents

`func (o *AnomalyIncidentStatusEditOpenApiVO) GetIncidents() []AnomalyBriefQueryVO`

GetIncidents returns the Incidents field if non-nil, zero value otherwise.

### GetIncidentsOk

`func (o *AnomalyIncidentStatusEditOpenApiVO) GetIncidentsOk() (*[]AnomalyBriefQueryVO, bool)`

GetIncidentsOk returns a tuple with the Incidents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncidents

`func (o *AnomalyIncidentStatusEditOpenApiVO) SetIncidents(v []AnomalyBriefQueryVO)`

SetIncidents sets Incidents field to given value.

### HasIncidents

`func (o *AnomalyIncidentStatusEditOpenApiVO) HasIncidents() bool`

HasIncidents returns a boolean if a field has been set.

### GetLevel

`func (o *AnomalyIncidentStatusEditOpenApiVO) GetLevel() int32`

GetLevel returns the Level field if non-nil, zero value otherwise.

### GetLevelOk

`func (o *AnomalyIncidentStatusEditOpenApiVO) GetLevelOk() (*int32, bool)`

GetLevelOk returns a tuple with the Level field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLevel

`func (o *AnomalyIncidentStatusEditOpenApiVO) SetLevel(v int32)`

SetLevel sets Level field to given value.

### HasLevel

`func (o *AnomalyIncidentStatusEditOpenApiVO) HasLevel() bool`

HasLevel returns a boolean if a field has been set.

### GetObjectType

`func (o *AnomalyIncidentStatusEditOpenApiVO) GetObjectType() string`

GetObjectType returns the ObjectType field if non-nil, zero value otherwise.

### GetObjectTypeOk

`func (o *AnomalyIncidentStatusEditOpenApiVO) GetObjectTypeOk() (*string, bool)`

GetObjectTypeOk returns a tuple with the ObjectType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetObjectType

`func (o *AnomalyIncidentStatusEditOpenApiVO) SetObjectType(v string)`

SetObjectType sets ObjectType field to given value.

### HasObjectType

`func (o *AnomalyIncidentStatusEditOpenApiVO) HasObjectType() bool`

HasObjectType returns a boolean if a field has been set.

### GetSearchKey

`func (o *AnomalyIncidentStatusEditOpenApiVO) GetSearchKey() string`

GetSearchKey returns the SearchKey field if non-nil, zero value otherwise.

### GetSearchKeyOk

`func (o *AnomalyIncidentStatusEditOpenApiVO) GetSearchKeyOk() (*string, bool)`

GetSearchKeyOk returns a tuple with the SearchKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSearchKey

`func (o *AnomalyIncidentStatusEditOpenApiVO) SetSearchKey(v string)`

SetSearchKey sets SearchKey field to given value.

### HasSearchKey

`func (o *AnomalyIncidentStatusEditOpenApiVO) HasSearchKey() bool`

HasSearchKey returns a boolean if a field has been set.

### GetSelectAll

`func (o *AnomalyIncidentStatusEditOpenApiVO) GetSelectAll() bool`

GetSelectAll returns the SelectAll field if non-nil, zero value otherwise.

### GetSelectAllOk

`func (o *AnomalyIncidentStatusEditOpenApiVO) GetSelectAllOk() (*bool, bool)`

GetSelectAllOk returns a tuple with the SelectAll field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelectAll

`func (o *AnomalyIncidentStatusEditOpenApiVO) SetSelectAll(v bool)`

SetSelectAll sets SelectAll field to given value.

### HasSelectAll

`func (o *AnomalyIncidentStatusEditOpenApiVO) HasSelectAll() bool`

HasSelectAll returns a boolean if a field has been set.

### GetStartTime

`func (o *AnomalyIncidentStatusEditOpenApiVO) GetStartTime() int64`

GetStartTime returns the StartTime field if non-nil, zero value otherwise.

### GetStartTimeOk

`func (o *AnomalyIncidentStatusEditOpenApiVO) GetStartTimeOk() (*int64, bool)`

GetStartTimeOk returns a tuple with the StartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartTime

`func (o *AnomalyIncidentStatusEditOpenApiVO) SetStartTime(v int64)`

SetStartTime sets StartTime field to given value.


### GetStatus

`func (o *AnomalyIncidentStatusEditOpenApiVO) GetStatus() int32`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *AnomalyIncidentStatusEditOpenApiVO) GetStatusOk() (*int32, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *AnomalyIncidentStatusEditOpenApiVO) SetStatus(v int32)`

SetStatus sets Status field to given value.


### GetTargetStatus

`func (o *AnomalyIncidentStatusEditOpenApiVO) GetTargetStatus() int32`

GetTargetStatus returns the TargetStatus field if non-nil, zero value otherwise.

### GetTargetStatusOk

`func (o *AnomalyIncidentStatusEditOpenApiVO) GetTargetStatusOk() (*int32, bool)`

GetTargetStatusOk returns a tuple with the TargetStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargetStatus

`func (o *AnomalyIncidentStatusEditOpenApiVO) SetTargetStatus(v int32)`

SetTargetStatus sets TargetStatus field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


