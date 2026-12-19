# SiteInfoForAbnormal

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Address** | Pointer to **string** | Address of the site. | [optional] 
**AlertNum** | Pointer to **int64** | Number of alerts associated with the site. | [optional] 
**AlertObscured** | Pointer to **bool** | Whether the alert count is obscured because it is greater than or equal to 1000 | [optional] 
**ApNum** | Pointer to [**AggregationHealth**](AggregationHealth.md) | Aggregated health statistics of access points in the site. | [optional] 
**GatewayHealth** | Pointer to **int32** | Gateway health status of the site. | [optional] 
**HealthIncident** | Pointer to [**AnomalyStatistic**](AnomalyStatistic.md) | Anomaly incident counts grouped by severity. | [optional] 
**Latitude** | Pointer to **float64** | Latitude of the site, ranging from -90 to 90. | [optional] 
**Longitude** | Pointer to **float64** | Longitude of the site, ranging from -180 to 180. | [optional] 
**Region** | Pointer to **string** | Country or region of the site. | [optional] 
**SiteHealthScore** | Pointer to **int32** | Health score of the site. | [optional] 
**SwitchNum** | Pointer to [**AggregationHealth**](AggregationHealth.md) | Aggregated health statistics of switches in the site. | [optional] 
**WiredClientNum** | Pointer to [**AggregationHealth**](AggregationHealth.md) | Aggregated health statistics of wired clients in the site. | [optional] 
**WirelessClientNum** | Pointer to [**AggregationHealth**](AggregationHealth.md) | Aggregated health statistics of wireless clients in the site. | [optional] 

## Methods

### NewSiteInfoForAbnormal

`func NewSiteInfoForAbnormal() *SiteInfoForAbnormal`

NewSiteInfoForAbnormal instantiates a new SiteInfoForAbnormal object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSiteInfoForAbnormalWithDefaults

`func NewSiteInfoForAbnormalWithDefaults() *SiteInfoForAbnormal`

NewSiteInfoForAbnormalWithDefaults instantiates a new SiteInfoForAbnormal object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAddress

`func (o *SiteInfoForAbnormal) GetAddress() string`

GetAddress returns the Address field if non-nil, zero value otherwise.

### GetAddressOk

`func (o *SiteInfoForAbnormal) GetAddressOk() (*string, bool)`

GetAddressOk returns a tuple with the Address field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAddress

`func (o *SiteInfoForAbnormal) SetAddress(v string)`

SetAddress sets Address field to given value.

### HasAddress

`func (o *SiteInfoForAbnormal) HasAddress() bool`

HasAddress returns a boolean if a field has been set.

### GetAlertNum

`func (o *SiteInfoForAbnormal) GetAlertNum() int64`

GetAlertNum returns the AlertNum field if non-nil, zero value otherwise.

### GetAlertNumOk

`func (o *SiteInfoForAbnormal) GetAlertNumOk() (*int64, bool)`

GetAlertNumOk returns a tuple with the AlertNum field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlertNum

`func (o *SiteInfoForAbnormal) SetAlertNum(v int64)`

SetAlertNum sets AlertNum field to given value.

### HasAlertNum

`func (o *SiteInfoForAbnormal) HasAlertNum() bool`

HasAlertNum returns a boolean if a field has been set.

### GetAlertObscured

`func (o *SiteInfoForAbnormal) GetAlertObscured() bool`

GetAlertObscured returns the AlertObscured field if non-nil, zero value otherwise.

### GetAlertObscuredOk

`func (o *SiteInfoForAbnormal) GetAlertObscuredOk() (*bool, bool)`

GetAlertObscuredOk returns a tuple with the AlertObscured field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlertObscured

`func (o *SiteInfoForAbnormal) SetAlertObscured(v bool)`

SetAlertObscured sets AlertObscured field to given value.

### HasAlertObscured

`func (o *SiteInfoForAbnormal) HasAlertObscured() bool`

HasAlertObscured returns a boolean if a field has been set.

### GetApNum

`func (o *SiteInfoForAbnormal) GetApNum() AggregationHealth`

GetApNum returns the ApNum field if non-nil, zero value otherwise.

### GetApNumOk

`func (o *SiteInfoForAbnormal) GetApNumOk() (*AggregationHealth, bool)`

GetApNumOk returns a tuple with the ApNum field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApNum

`func (o *SiteInfoForAbnormal) SetApNum(v AggregationHealth)`

SetApNum sets ApNum field to given value.

### HasApNum

`func (o *SiteInfoForAbnormal) HasApNum() bool`

HasApNum returns a boolean if a field has been set.

### GetGatewayHealth

`func (o *SiteInfoForAbnormal) GetGatewayHealth() int32`

GetGatewayHealth returns the GatewayHealth field if non-nil, zero value otherwise.

### GetGatewayHealthOk

`func (o *SiteInfoForAbnormal) GetGatewayHealthOk() (*int32, bool)`

GetGatewayHealthOk returns a tuple with the GatewayHealth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGatewayHealth

`func (o *SiteInfoForAbnormal) SetGatewayHealth(v int32)`

SetGatewayHealth sets GatewayHealth field to given value.

### HasGatewayHealth

`func (o *SiteInfoForAbnormal) HasGatewayHealth() bool`

HasGatewayHealth returns a boolean if a field has been set.

### GetHealthIncident

`func (o *SiteInfoForAbnormal) GetHealthIncident() AnomalyStatistic`

GetHealthIncident returns the HealthIncident field if non-nil, zero value otherwise.

### GetHealthIncidentOk

`func (o *SiteInfoForAbnormal) GetHealthIncidentOk() (*AnomalyStatistic, bool)`

GetHealthIncidentOk returns a tuple with the HealthIncident field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHealthIncident

`func (o *SiteInfoForAbnormal) SetHealthIncident(v AnomalyStatistic)`

SetHealthIncident sets HealthIncident field to given value.

### HasHealthIncident

`func (o *SiteInfoForAbnormal) HasHealthIncident() bool`

HasHealthIncident returns a boolean if a field has been set.

### GetLatitude

`func (o *SiteInfoForAbnormal) GetLatitude() float64`

GetLatitude returns the Latitude field if non-nil, zero value otherwise.

### GetLatitudeOk

`func (o *SiteInfoForAbnormal) GetLatitudeOk() (*float64, bool)`

GetLatitudeOk returns a tuple with the Latitude field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLatitude

`func (o *SiteInfoForAbnormal) SetLatitude(v float64)`

SetLatitude sets Latitude field to given value.

### HasLatitude

`func (o *SiteInfoForAbnormal) HasLatitude() bool`

HasLatitude returns a boolean if a field has been set.

### GetLongitude

`func (o *SiteInfoForAbnormal) GetLongitude() float64`

GetLongitude returns the Longitude field if non-nil, zero value otherwise.

### GetLongitudeOk

`func (o *SiteInfoForAbnormal) GetLongitudeOk() (*float64, bool)`

GetLongitudeOk returns a tuple with the Longitude field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLongitude

`func (o *SiteInfoForAbnormal) SetLongitude(v float64)`

SetLongitude sets Longitude field to given value.

### HasLongitude

`func (o *SiteInfoForAbnormal) HasLongitude() bool`

HasLongitude returns a boolean if a field has been set.

### GetRegion

`func (o *SiteInfoForAbnormal) GetRegion() string`

GetRegion returns the Region field if non-nil, zero value otherwise.

### GetRegionOk

`func (o *SiteInfoForAbnormal) GetRegionOk() (*string, bool)`

GetRegionOk returns a tuple with the Region field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegion

`func (o *SiteInfoForAbnormal) SetRegion(v string)`

SetRegion sets Region field to given value.

### HasRegion

`func (o *SiteInfoForAbnormal) HasRegion() bool`

HasRegion returns a boolean if a field has been set.

### GetSiteHealthScore

`func (o *SiteInfoForAbnormal) GetSiteHealthScore() int32`

GetSiteHealthScore returns the SiteHealthScore field if non-nil, zero value otherwise.

### GetSiteHealthScoreOk

`func (o *SiteInfoForAbnormal) GetSiteHealthScoreOk() (*int32, bool)`

GetSiteHealthScoreOk returns a tuple with the SiteHealthScore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSiteHealthScore

`func (o *SiteInfoForAbnormal) SetSiteHealthScore(v int32)`

SetSiteHealthScore sets SiteHealthScore field to given value.

### HasSiteHealthScore

`func (o *SiteInfoForAbnormal) HasSiteHealthScore() bool`

HasSiteHealthScore returns a boolean if a field has been set.

### GetSwitchNum

`func (o *SiteInfoForAbnormal) GetSwitchNum() AggregationHealth`

GetSwitchNum returns the SwitchNum field if non-nil, zero value otherwise.

### GetSwitchNumOk

`func (o *SiteInfoForAbnormal) GetSwitchNumOk() (*AggregationHealth, bool)`

GetSwitchNumOk returns a tuple with the SwitchNum field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSwitchNum

`func (o *SiteInfoForAbnormal) SetSwitchNum(v AggregationHealth)`

SetSwitchNum sets SwitchNum field to given value.

### HasSwitchNum

`func (o *SiteInfoForAbnormal) HasSwitchNum() bool`

HasSwitchNum returns a boolean if a field has been set.

### GetWiredClientNum

`func (o *SiteInfoForAbnormal) GetWiredClientNum() AggregationHealth`

GetWiredClientNum returns the WiredClientNum field if non-nil, zero value otherwise.

### GetWiredClientNumOk

`func (o *SiteInfoForAbnormal) GetWiredClientNumOk() (*AggregationHealth, bool)`

GetWiredClientNumOk returns a tuple with the WiredClientNum field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWiredClientNum

`func (o *SiteInfoForAbnormal) SetWiredClientNum(v AggregationHealth)`

SetWiredClientNum sets WiredClientNum field to given value.

### HasWiredClientNum

`func (o *SiteInfoForAbnormal) HasWiredClientNum() bool`

HasWiredClientNum returns a boolean if a field has been set.

### GetWirelessClientNum

`func (o *SiteInfoForAbnormal) GetWirelessClientNum() AggregationHealth`

GetWirelessClientNum returns the WirelessClientNum field if non-nil, zero value otherwise.

### GetWirelessClientNumOk

`func (o *SiteInfoForAbnormal) GetWirelessClientNumOk() (*AggregationHealth, bool)`

GetWirelessClientNumOk returns a tuple with the WirelessClientNum field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWirelessClientNum

`func (o *SiteInfoForAbnormal) SetWirelessClientNum(v AggregationHealth)`

SetWirelessClientNum sets WirelessClientNum field to given value.

### HasWirelessClientNum

`func (o *SiteInfoForAbnormal) HasWirelessClientNum() bool`

HasWirelessClientNum returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


